package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusConfirmed OrderStatus = "confirmed"
	StatusPreparing OrderStatus = "preparing"
	StatusReady     OrderStatus = "ready"
	StatusServed    OrderStatus = "served"
	StatusCancelled OrderStatus = "cancelled"
)

type OrderItem struct {
	ItemID    primitive.ObjectID `json:"item_id" bson:"item_id"`
	Name      string             `json:"name" bson:"name"`
	Quantity  int                `json:"quantity" bson:"quantity"`
	Price     float64            `json:"price" bson:"price"`
	Notes     string             `json:"notes,omitempty" bson:"notes,omitempty"`
}

type Order struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderNumber string             `json:"order_number" bson:"order_number"`
	TableNumber string             `json:"table_number" bson:"table_number"`
	Items       []OrderItem        `json:"items" bson:"items"`
	TotalAmount float64            `json:"total_amount" bson:"total_amount"`
	Status      OrderStatus        `json:"status" bson:"status"`
	CreatedBy   primitive.ObjectID `json:"created_by" bson:"created_by"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

type CreateOrderRequest struct {
	TableNumber string      `json:"table_number" binding:"required"`
	Items       []OrderItem `json:"items" binding:"required,min=1"`
}

type UpdateOrderRequest struct {
	Status OrderStatus `json:"status" binding:"required"`
}

type KOT struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderID     primitive.ObjectID `json:"order_id" bson:"order_id"`
	OrderNumber string             `json:"order_number" bson:"order_number"`
	TableNumber string             `json:"table_number" bson:"table_number"`
	Items       []OrderItem        `json:"items" bson:"items"`
	Status      OrderStatus        `json:"status" bson:"status"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}
