package view

import (
	"net/http"
	"strconv"

	"prime-generator/db"
	"prime-generator/handler"
	"prime-generator/objects"

	"github.com/gin-gonic/gin"
)

// GeneratePrime handles prime generation requests over HTTP (supports both POST JSON and GET query parameters).
func (v *View) GeneratePrime(ctx *gin.Context) {
	var req handler.GeneratePrimeRequest

	// Bind Query Parameters for GET, or JSON body for POST/PUT
	var bindErr error
	if ctx.Request.Method == http.MethodGet {
		bindErr = ctx.ShouldBindQuery(&req)
	} else {
		bindErr = ctx.ShouldBind(&req)
	}

	if bindErr != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": bindErr.Error()})
		return
	}

	res, err := v.handler.GeneratePrime(ctx, req)
	if err != nil {
		objErr, ok := err.(*objects.GenericError)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, objects.InternalServerError)
			return
		}

		ctx.AbortWithStatusJSON(objErr.StatusCode, objErr)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// GetHistory returns recent prime generation executions from the database.
func (v *View) GetHistory(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}

	dbInstance := v.handler.GetDB()
	if dbInstance == nil {
		ctx.JSON(http.StatusOK, []any{})
		return
	}

	records, err := dbInstance.GetRecentExecutions(limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if records == nil {
		records = []db.ExecutionRecord{}
	}

	ctx.JSON(http.StatusOK, records)
}
