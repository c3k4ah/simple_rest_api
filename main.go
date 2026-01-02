package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type order struct {
	ID            int     `json:"id"`
	CustomerTable int     `json:"customer_table"`
	FoodKey       string  `json:"food_key"`
	Amount        float64 `json:"amount"`
}

var orders = []order{
	{ID: 1, CustomerTable: 5, FoodKey: "burger_king", Amount: 2.50},
	{ID: 2, CustomerTable: 3, FoodKey: "pizza", Amount: 8.00},
	{ID: 3, CustomerTable: 1, FoodKey: "salad", Amount: 5.00},
}

func getOrders(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, orders)
}

func getOrderByID(id string) (*order, error) {
	covertedId, err := strconv.Atoi(id)

	if err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}

	for i, a := range orders {
		if a.ID == covertedId {
			return &orders[i], nil
		}
	}
	return nil, fmt.Errorf("order not found")
}

func getOneOrder(c *gin.Context) {
	id := c.Param("id")

	order, err := getOrderByID(id)

	if err == nil {
		c.IndentedJSON(http.StatusOK, order)
		return
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "order not found"})
}

func addOrder(c *gin.Context) {
	var newOrder order

	if err := c.BindJSON(&newOrder); err != nil {
		return
	}

	orders = append(orders, newOrder)
	c.IndentedJSON(http.StatusCreated, newOrder)
}

func updateOrder(c *gin.Context) {
	id := c.Param("id")
	var updatedOrder order
	order, err := getOrderByID(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "order not found"})
		return
	}

	if err := c.BindJSON(&updatedOrder); err != nil {
		return
	}

	order.CustomerTable = updatedOrder.CustomerTable
	order.FoodKey = updatedOrder.FoodKey
	order.Amount = updatedOrder.Amount

	c.IndentedJSON(http.StatusOK, order)

}

func main() {
	r := gin.Default()
	r.GET("/orders", getOrders)
	r.GET("/orders/:id", getOneOrder)
	r.PATCH("/orders/:id", updateOrder)
	r.POST("/orders", addOrder)
	r.Run(":8080")
}
