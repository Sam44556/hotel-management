package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Sam44556/hotel-management/services/room-service/internal/application/usecase"
	"github.com/Sam44556/hotel-management/services/room-service/internal/domain"
)

type RoomHandler struct {
	roomUseCase *usecase.RoomUseCase
}

func NewRoomHandler(uc *usecase.RoomUseCase) *RoomHandler {
	return &RoomHandler{
		roomUseCase: uc,
	}
}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	var req CreateRoomRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	room, err := h.roomUseCase.CreateRoom(
		c.Request.Context(),
		toCreateRoomInput(req),
	)

	if err != nil {
		handleRoomError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "room created successfully",
		"data":    toRoomResponse(room),
	})
}

func (h *RoomHandler) GetRoom(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid room ID",
		})
		return
	}

	room, err := h.roomUseCase.GetRoom(
		c.Request.Context(),
		id,
	)

	if err != nil {
		handleRoomError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": toRoomResponse(room),
	})
}

func (h *RoomHandler) ListRooms(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "page must be a number",
		})
		return
	}

	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "page_size must be a number",
		})
		return
	}

	rooms, err := h.roomUseCase.ListRooms(
		c.Request.Context(),
		page,
		pageSize,
	)

	if err != nil {
		handleRoomError(c, err)
		return
	}

	data := make([]RoomResponse, 0, len(rooms))

	for i := range rooms {
		data = append(data, toRoomResponse(&rooms[i]))
	}

	c.JSON(http.StatusOK, RoomListResponse{
		Data:     data,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *RoomHandler) UpdateRoom(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid room ID",
		})
		return
	}

	var req UpdateRoomRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	room, err := h.roomUseCase.UpdateRoom(
		c.Request.Context(),
		toUpdateRoomInput(id, req),
	)

	if err != nil {
		handleRoomError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "room updated successfully",
		"data":    toRoomResponse(room),
	})
}

func (h *RoomHandler) DeleteRoom(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid room ID",
		})
		return
	}

	err := h.roomUseCase.DeleteRoom(
		c.Request.Context(),
		id,
	)

	if err != nil {
		handleRoomError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "room deleted successfully",
	})
}

func handleRoomError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidRoomNumber),
		errors.Is(err, domain.ErrInvalidFloor),
		errors.Is(err, domain.ErrInvalidCapacity),
		errors.Is(err, domain.ErrInvalidPrice),
		errors.Is(err, domain.ErrInvalidRoomType),
		errors.Is(err, domain.ErrInvalidRoomStatus),
		errors.Is(err, usecase.ErrInvalidPagination):

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, domain.ErrRoomNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, domain.ErrRoomNumberExists):
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, usecase.ErrCannotDeleteOccupiedRoom):
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
	}
}
