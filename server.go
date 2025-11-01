package main

import (
	"vivek-ray/text_sharing/conf"
	"vivek-ray/text_sharing/connections/pgclient"
	"vivek-ray/text_sharing/controller"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func main() {
	conf.LoadEnv()
	pgclient.InitDB()

	router := gin.Default()
	router.Use(gin.Recovery())

	// Serve HTML file
	router.StaticFile("/", "./templates/contacts.html")

	// Contact endpoints
	router.POST("/api/contacts", controller.CreateContact)
	router.GET("/api/contacts", controller.ListContacts)
	router.GET("/api/contacts/search", controller.SearchContacts)
	router.GET("/api/contacts/:id", controller.GetContact)
	router.PUT("/api/contacts/:id", controller.UpdateContact)
	router.DELETE("/api/contacts/:id", controller.DeleteContact)
	router.GET("/api/contacts/user/:userId", controller.GetContactsByUser)

	if err := router.Run(":8080"); err != nil {
		log.Error().Err(err).Msgf("Error starting server %v", err.Error())
		return
	}
}
