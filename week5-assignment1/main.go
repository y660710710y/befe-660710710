package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type Artist struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Song string  `json:"song"`
	Release_date string `json:"release_date"`
}

var artists = []Artist{
	{ID: "1", Name: "Taylor Swift", Song: "Lover", Release_date: "23-08-2019"},
	{ID: "2", Name: "Lana Del Rey", Song: "Sommertime", Release_date: "22-06-2012"},
	{ID: "3", Name: "Adele", Song: "Rolling in the Deep", Release_date: "29-11-2010"},
	{ID: "4", Name: "Nirvana", Song: "Smells Like Teen Spirit", Release_date: "10-09-1991"},
	{ID: "5", Name: "Lady Gaga", Song: "Bad Romance", Release_date: "26-10-2009"},
}

func getArtists(c *gin.Context) {
	songQuery := c.Query("song")

	if songQuery != "" {
		filter := []Artist{}
		for _, artist := range artists {
			if artist.Song == songQuery {
				filter = append(filter, artist)
			}
		}
		c.JSON(http.StatusOK, filter)
		return
	}
	c.JSON(http.StatusOK, artists)
}

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "healthy"})
	})

	api := r.Group("/api/v1")
	{
		api.GET("/Artists", getArtists)
	}

	r.Run(":8080")
	//
}