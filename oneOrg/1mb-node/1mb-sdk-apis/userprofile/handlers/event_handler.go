package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/events"
	"github.com/muhammadtalha198/did-sdk-apis/utils"
)

const waitTxEventTimeout = 5 * time.Second

// WaitTxEvent godoc
// @Summary Wait for transaction event
// @Description Wait for a chaincode event matching the provided transaction ID.
// @Tags events
// @Produce json
// @Security ApiKeyAuth
// @Param txId path string true "Transaction ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 504 {object} map[string]interface{}
// @Router /api/events/WaitTxEvent/{txId} [get]
func WaitTxEvent(hub *events.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		txID := c.Param("txId")
		if txID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "txId path parameter is required"))
			return
		}

		sub := hub.Subscribe()
		defer hub.Unsubscribe(sub)

		// Fast path: the tx event may have already arrived before this request started.
		if cached, ok := hub.GetByTransaction(txID, ""); ok {
			utils.SendSuccess(c, "Transaction event received", cached)
			return
		}

		timer := time.NewTimer(waitTxEventTimeout)
		defer timer.Stop()

		for {
			select {
			case <-c.Request.Context().Done():
				return
			case <-timer.C:
				utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeSDK, http.StatusGatewayTimeout, "timed out waiting for transaction event"))
				return
			case msg, ok := <-sub:
				if !ok {
					utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeSDK, http.StatusInternalServerError, "event stream unavailable"))
					return
				}
				if msg.TransactionID != txID {
					continue
				}
				utils.SendSuccess(c, "Transaction event received", msg)
				return
			}
		}
	}
}
