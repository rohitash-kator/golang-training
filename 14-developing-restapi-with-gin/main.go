package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums []album = []album{
	{
		ID:     "1",
		Title:  "Blue Train",
		Artist: "John Coltrane",
		Price:  56.99,
	},
	{
		ID:     "2",
		Title:  "Jeru",
		Artist: "Gerry Mulligan",
		Price:  17.99,
	},
	{
		ID:     "3",
		Title:  "Serah Vaughan and Clifford Brown",
		Artist: "Sarah Vaughan",
		Price:  39.99,
	},
}

func main() {
	router := gin.Default()

	router.GET("/albums", getAlbums)
	router.POST("/albums", addAlbum)
	router.GET("/albums/:id", getAlbumByID)

	router.Run("localhost:8080")
}

func getAlbums(ctx *gin.Context) {
	ctx.IndentedJSON(http.StatusOK, albums)
}

func addAlbum(ctx *gin.Context) {
	var newAlbum album

	err := ctx.ShouldBindJSON(&newAlbum)

	if err != nil {
		return
	}

	albums = append(albums, newAlbum)

	ctx.IndentedJSON(http.StatusCreated, newAlbum)
}

func getAlbumByID(ctx *gin.Context) {
	id := ctx.Param("id")

	for _, album := range albums {
		if id == album.ID {
			ctx.IndentedJSON(http.StatusOK, album)
			return
		}
	}

	ctx.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}
