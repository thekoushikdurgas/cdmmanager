package controller

import (
	"net/http"
	"strconv"
	"vivek-ray/text_sharing/connections/pgclient"
	"vivek-ray/text_sharing/models"

	"github.com/gin-gonic/gin"
)

// CreateContact creates a new contact
func CreateContact(c *gin.Context) {
	var contact models.Contact

	if err := c.ShouldBindJSON(&contact); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "success": false})
		return
	}

	// Validate required fields
	if contact.Email == "" || contact.FirstName == "" || contact.LastName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email, first_name, and last_name are required", "success": false})
		return
	}

	contact.FullName = contact.FirstName + " " + contact.LastName

	contactRepo := models.NewContactsRepo(pgclient.PostgreSQLClient.Client)
	ctx := c.Request.Context()

	if err := contactRepo.Create(ctx, &contact); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "success": false})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Contact created successfully", "data": contact, "success": true})
}

// GetContact retrieves a contact by ID
func GetContact(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID", "success": false})
		return
	}

	contactRepo := models.NewContactsRepo(pgclient.PostgreSQLClient.Client)
	ctx := c.Request.Context()

	contact, err := contactRepo.GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contact not found", "success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": contact, "success": true})
}

// ListContacts retrieves all contacts with pagination
func ListContacts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	contactRepo := models.NewContactsRepo(pgclient.PostgreSQLClient.Client)
	ctx := c.Request.Context()

	contacts, total, err := contactRepo.GetAll(ctx, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      contacts,
		"total":     total,
		"page":      page,
		"limit":     limit,
		"success":   true,
	})
}

// SearchContacts searches contacts by query string
func SearchContacts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'q' is required", "success": false})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	contactRepo := models.NewContactsRepo(pgclient.PostgreSQLClient.Client)
	ctx := c.Request.Context()

	contacts, total, err := contactRepo.Search(ctx, query, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    contacts,
		"total":   total,
		"page":    page,
		"limit":   limit,
		"query":   query,
		"success": true,
	})
}

// UpdateContact updates an existing contact
func UpdateContact(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID", "success": false})
		return
	}

	var contact models.Contact
	if err := c.ShouldBindJSON(&contact); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "success": false})
		return
	}

	contact.ID = id
	if contact.FirstName != "" && contact.LastName != "" {
		contact.FullName = contact.FirstName + " " + contact.LastName
	}

	contactRepo := models.NewContactsRepo(pgclient.PostgreSQLClient.Client)
	ctx := c.Request.Context()

	if err := contactRepo.Update(ctx, &contact); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Contact updated successfully", "data": contact, "success": true})
}

// DeleteContact deletes a contact by ID
func DeleteContact(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID", "success": false})
		return
	}

	contactRepo := models.NewContactsRepo(pgclient.PostgreSQLClient.Client)
	ctx := c.Request.Context()

	if err := contactRepo.Delete(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Contact deleted successfully", "success": true})
}

// GetContactsByUser retrieves contacts by user_id
func GetContactsByUser(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user ID is required", "success": false})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	contactRepo := models.NewContactsRepo(pgclient.PostgreSQLClient.Client)
	ctx := c.Request.Context()

	contacts, total, err := contactRepo.GetByUserID(ctx, userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    contacts,
		"total":   total,
		"page":    page,
		"limit":   limit,
		"user_id": userID,
		"success": true,
	})
}

