package reservations

import (
	"fmt"
	"net/http"
	"strconv"

	"example.com/airline-reservation/models"
	"github.com/labstack/echo/v4"
)

type ReservationHandler struct {
	service ReservationService
}

func NewReservationHandler(service ReservationService) *ReservationHandler {
	return &ReservationHandler{service: service}
}

// POST /reservations/create
func (h *ReservationHandler) CreateReservation(c echo.Context) error {
    var reservation models.Reservation

    if err := c.Bind(&reservation); err != nil {
        return c.JSON(http.StatusBadRequest, echo.Map{"error": "درخواست نامعتبر است", "details": err.Error()})
    }

    // لاگ بررسی مقدار دریافتی
    fmt.Printf("📦 Reservation Payload: user_id=%d, seat_id=%d\n", reservation.UserID, reservation.SeatID)

    if reservation.UserID == 0 || reservation.SeatID == 0 {
        return c.JSON(http.StatusBadRequest, echo.Map{"error": "اطلاعات ناقص: user_id یا seat_id صفر است"})
    }

    err := h.service.CreateReservation(&reservation)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
    }

    return c.JSON(http.StatusCreated, reservation)
}


// GET /reservations/get/:id
func (h *ReservationHandler) GetReservationByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "شناسه نامعتبر است"})
	}
	reservation, err := h.service.GetReservationByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "رزرو یافت نشد"})
	}
	return c.JSON(http.StatusOK, reservation)
}

// GET /reservations/user/:userID
func (h *ReservationHandler) GetReservationsByUser(c echo.Context) error {
	userIDParam := c.Param("userID")
	userID, err := strconv.Atoi(userIDParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "شناسه کاربر نامعتبر است"})
	}
	reservations, err := h.service.GetReservationsByUser(uint(userID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "خطا در دریافت رزروها"})
	}
	return c.JSON(http.StatusOK, reservations)
}
