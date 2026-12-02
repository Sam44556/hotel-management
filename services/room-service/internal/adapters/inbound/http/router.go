package http

import (
	"github.com/gin-gonic/gin"

	"github.com/Sam44556/hotel-management/services/room-service/internal/adapters/inbound/http/handler"
)

func NewRouter(roomHandler *handler.RoomHandler) *gin.Engine {
	router := gin.Default()

	api := router.Group("/api/v1")
	{
		rooms := api.Group("/rooms")
		{
			rooms.POST("", roomHandler.CreateRoom)
			rooms.GET("", roomHandler.ListRooms)
			rooms.GET("/:id", roomHandler.GetRoom)
			rooms.PUT("/:id", roomHandler.UpdateRoom)
			rooms.DELETE("/:id", roomHandler.DeleteRoom)
		}
	}

	return router
}
