package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"chefintel/backend/config"
	"chefintel/backend/models"
)

func GetKOTs(c *gin.Context) {
	// Get orders that need kitchen attention
	filter := bson.M{
		"status": bson.M{
			"$in": []models.OrderStatus{
				models.StatusPending,
				models.StatusConfirmed,
				models.StatusPreparing,
			},
		},
	}

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}})
	cursor, err := config.DB.Collection("orders").Find(c.Request.Context(), filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch KOTs"})
		return
	}
	defer cursor.Close(c.Request.Context())

	var orders []models.Order
	if err = cursor.All(c.Request.Context(), &orders); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode KOTs"})
		return
	}

	// Convert orders to KOTs
	kots := make([]models.KOT, len(orders))
	for i, order := range orders {
		kots[i] = models.KOT{
			ID:          order.ID,
			OrderID:     order.ID,
			OrderNumber: order.OrderNumber,
			TableNumber: order.TableNumber,
			Items:       order.Items,
			Status:      order.Status,
			CreatedAt:   order.CreatedAt,
			UpdatedAt:   order.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, kots)
}

func GetKOT(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid KOT ID"})
		return
	}

	var order models.Order
	err = config.DB.Collection("orders").FindOne(c.Request.Context(), bson.M{"_id": objectID}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "KOT not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	kot := models.KOT{
		ID:          order.ID,
		OrderID:     order.ID,
		OrderNumber: order.OrderNumber,
		TableNumber: order.TableNumber,
		Items:       order.Items,
		Status:      order.Status,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}

	c.JSON(http.StatusOK, kot)
}

func UpdateKOTStatus(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid KOT ID"})
		return
	}

	var req models.UpdateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status transition (kitchen can only set to preparing or ready)
	if req.Status != models.StatusPreparing && req.Status != models.StatusReady {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status for kitchen update"})
		return
	}

	update := bson.M{
		"$set": bson.M{
			"status":     req.Status,
			"updated_at": time.Now(),
		},
	}

	result, err := config.DB.Collection("orders").UpdateOne(
		c.Request.Context(),
		bson.M{"_id": objectID},
		update,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update KOT"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "KOT not found"})
		return
	}

	var updatedOrder models.Order
	config.DB.Collection("orders").FindOne(c.Request.Context(), bson.M{"_id": objectID}).Decode(&updatedOrder)

	kot := models.KOT{
		ID:          updatedOrder.ID,
		OrderID:     updatedOrder.ID,
		OrderNumber: updatedOrder.OrderNumber,
		TableNumber: updatedOrder.TableNumber,
		Items:       updatedOrder.Items,
		Status:      updatedOrder.Status,
		CreatedAt:   updatedOrder.CreatedAt,
		UpdatedAt:   updatedOrder.UpdatedAt,
	}

	c.JSON(http.StatusOK, kot)
}
