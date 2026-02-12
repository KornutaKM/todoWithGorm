package response

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type ErrorResponse struct {
	Message string
	Time    time.Time
}

func (e *ErrorResponse) ToString() string {
	b, err := json.MarshalIndent(e, "", "   ")
	if err != nil {
		return fmt.Sprintf("ErrorDTO{Message: %q, Time: %v}", e.Message, e.Time)
	}
	return string(b)
}

func WriteJSONResponse(w http.ResponseWriter, response any, statusCode int) {
	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(&response)
	if err != nil {
		log.Printf("Error writing response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
