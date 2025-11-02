package controllers

import (
	"database/sql"
	"github.com/Ahm3d5haikh/go-gin-solid-api/config"
	"github.com/Ahm3d5haikh/go-gin-solid-api/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GET /books
func GetBooks(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, title, author FROM books")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		books = append(books, b)
	}

	c.JSON(http.StatusOK, gin.H{"books": books})
}

// POST /books
func CreateBook(c *gin.Context) {
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := config.DB.Exec("INSERT INTO books (title, author) VALUES (?, ?)", book.Title, book.Author)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	book.ID = int(id)
	c.JSON(http.StatusOK, gin.H{"message": "Book added successfully!", "book": book})
}

// GET /books/:id
func GetBookByID(c *gin.Context) {
	id := c.Param("id")
	var book models.Book

	err := config.DB.QueryRow("SELECT id, title, author FROM books WHERE id = ?", id).
		Scan(&book.ID, &book.Title, &book.Author)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"message": "Book not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, book)
}

// PUT /books/:id
func UpdateBook(c *gin.Context) {
	id := c.Param("id")
	var book models.Book

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := config.DB.Exec("UPDATE books SET title=?, author=? WHERE id=?", book.Title, book.Author, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Book not found"})
		return
	}

	book.ID, _ = strconv.Atoi(id)
	c.JSON(http.StatusOK, gin.H{"message": "Book updated successfully!", "book": book})
}

// DELETE /books/:id
func DeleteBook(c *gin.Context) {
	id := c.Param("id")

	result, err := config.DB.Exec("DELETE FROM books WHERE id=?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Book not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book deleted successfully!"})
}
