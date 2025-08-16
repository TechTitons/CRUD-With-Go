package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func HelloWorld(c *gin.Context) {
	
	c.Header("Content-Type", "application/json")

	c.JSON(http.StatusOK, "Hello World")
}

func Lebaa(c *gin.Context) {
	var payload Person

	err := c.ShouldBind(&payload)
	if err != nil {
		log.Println(err)
	}

	c.JSON(http.StatusCreated, payload)
}

func UpdatePerson(c *gin.Context) {
	var payload Person
	err := c.ShouldBind(&payload)
	if err != nil {
		log.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Person updated successfully",
		"data":    payload,
	})
}

func main() {
	router := gin.Default()

	router.GET("/hello", HelloWorld)

	router.POST("/Lebaaa", Lebaa)

	router.PUT("/update-person", UpdatePerson)

	

	

	log.Println("Gin Server is starting at port 8080")

	err := router.Run(":8081")
	if err != nil {
		log.Println(err)
	}
}
