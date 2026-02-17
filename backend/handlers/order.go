package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"chefintel/backend/config"
	"chefintel/backend/models"
)

func CreateOrder(c *gin.Context) {
	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	userIDStr := userID.(string)
	userObjectID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Calculate total amount
	var totalAmount float64
	for _, item := range req.Items {
		totalAmount += item.Price * float64(item.Quantity)
	}

	// Generate order number
	orderNumber := generateOrderNumber()

	order := models.Order{
		ID:          primitive.NewObjectID(),
		OrderNumber: orderNumber,
		TableNumber: req.TableNumber,
		Items:       req.Items,
		TotalAmount: totalAmount,
		Status:      models.StatusPending,
		CreatedBy:   userObjectID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = config.DB.Collection("orders").InsertOne(c.Request.Context(), order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	c.JSON(http.StatusCreated, order)
}

func GetOrders(c *gin.Context) {
	role, _ := c.Get("role")
	userRole := role.(models.UserRole)

	var filter bson.M
	if userRole == models.RoleKitchen {
		// Kitchen can only see pending, confirmed, and preparing orders
		filter = bson.M{
			"status": bson.M{
				"$in": []models.OrderStatus{models.StatusPending, models.StatusConfirmed, models.StatusPreparing},
			},
		}
	} else {
		// Front desk and admin can see all orders
		filter = bson.M{}
	}

	cursor, err := config.DB.Collection("orders").Find(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}
	defer cursor.Close(c.Request.Context())

	var orders []models.Order
	if err = cursor.All(c.Request.Context(), &orders); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

func GetOrder(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	var order models.Order
	err = config.DB.Collection("orders").FindOne(c.Request.Context(), bson.M{"_id": objectID}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, order)
}

func UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	var req models.UpdateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update order"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	var updatedOrder models.Order
	config.DB.Collection("orders").FindOne(c.Request.Context(), bson.M{"_id": objectID}).Decode(&updatedOrder)
	c.JSON(http.StatusOK, updatedOrder)
}

func generateOrderNumber() string {
	return "ORD-" + time.Now().Format("20060102150405")
}
