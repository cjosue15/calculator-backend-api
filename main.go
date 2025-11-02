package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/rs/cors"
)

type Data struct {
	Number1 *int `json:"number1"`
	Number2 *int `json:"number2"`
}

type SumData struct {
	Numbers *[]float64 `json:"numbers"`
}

type SuccessResponse struct {
	Message string  `json:"message"`
	Code    int     `json:"code"`
	Result  float64 `json:"result"`
}

type ErrorResponse struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

func validateNumbers(data Data) (int, int, error) {
	if data.Number1 == nil || data.Number2 == nil {
		return 0, 0, fmt.Errorf("both number1 and number2 are required")
	}

	return *data.Number1, *data.Number2, nil
}

func (d *Data) UnmarshalJSON(b []byte) error {
	var tmp map[string]any
	if err := json.Unmarshal(b, &tmp); err != nil {
		return err
	}

	n1, ok1 := tmp["number1"].(float64)
	n2, ok2 := tmp["number2"].(float64)
	if !ok1 || !ok2 {
		return fmt.Errorf("both number1 and number2 must be numeric")
	}

	i1 := int(n1)
	i2 := int(n2)
	d.Number1 = &i1
	d.Number2 = &i2
	return nil
}

func (s *SumData) UnmarshalJSON(data []byte) error {
	var aux struct {
		Numbers []any `json:"numbers"`
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if len(aux.Numbers) == 0 {
		return fmt.Errorf("the array of numbers cannot be empty")
	}

	numbers := make([]float64, len(aux.Numbers))

	for i, v := range aux.Numbers {
		switch n := v.(type) {
		case float64:
			numbers[i] = n
		case string:
			return fmt.Errorf("numbers[%d] must be a number, got string: %q", i, n)
		default:
			return fmt.Errorf("numbers[%d] must be a number", i)
		}
	}

	s.Numbers = &numbers

	return nil
}

func handleAdd(w http.ResponseWriter, r *http.Request) {
	var data Data

	err := json.NewDecoder(r.Body).Decode(&data)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error(), Code: 400})
		return
	}

	number1, number2, err := validateNumbers(data)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: err.Error(),
			Code:  400,
		})
		return
	}

	sum := float64(number1) + float64(number2)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Message: "Successfully added two numbers", Code: 200, Result: sum})
}

func handleSubsctract(w http.ResponseWriter, r *http.Request) {
	var data Data

	err := json.NewDecoder(r.Body).Decode(&data)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error decoding the content", Code: 400})
		return
	}

	number1, number2, err := validateNumbers(data)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: err.Error(),
			Code:  400,
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Message: "Successfully subtracted two numbers", Code: 200, Result: float64(number1) - float64(number2)})
}

func handleMultiply(w http.ResponseWriter, r *http.Request) {
	var data Data

	err := json.NewDecoder(r.Body).Decode(&data)

	fmt.Println(err)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error decoding the content", Code: 400})
		return
	}

	number1, number2, err := validateNumbers(data)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: err.Error(),
			Code:  400,
		})
		return
	}

	multiply := float64(number1) * float64(number2)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Message: "Successfully multiplied two numbers", Code: 200, Result: multiply})
}

func handleDivide(w http.ResponseWriter, r *http.Request) {
	var data Data

	err := json.NewDecoder(r.Body).Decode(&data)

	fmt.Println(err)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error(), Code: 400})
		return
	}

	number1, number2, err := validateNumbers(data)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: err.Error(),
			Code:  400,
		})
		return
	}

	if number2 == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: "The divisor cannot be zero",
			Code:  400,
		})
		return
	}

	multiply := float64(number1) / float64(number2)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Message: "Successfully divided two numbers", Code: 200, Result: multiply})
}

func handleSum(w http.ResponseWriter, r *http.Request) {
	var data SumData

	err := json.NewDecoder(r.Body).Decode(&data)

	fmt.Println(err)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error(), Code: 400})
		return
	}

	if data.Numbers == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "The array of numbers can not be empty", Code: 400})
		return
	}

	finalSum := 0.0
	for _, v := range *data.Numbers {
		finalSum += v
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{Message: "Successfully numbers added", Code: 200, Result: finalSum})
}

func main() {

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	http.HandleFunc("POST /add", handleAdd)
	http.HandleFunc("POST /substract", handleSubsctract)
	http.HandleFunc("POST /multiply", handleMultiply)
	http.HandleFunc("POST /divide", handleDivide)
	http.HandleFunc("POST /sum", handleSum)

	handler := cors.AllowAll().Handler(http.DefaultServeMux)

	err := http.ListenAndServe(":8080", handler)

	if err != nil {
		fmt.Println("Server failed to start:", err)
	}

	logger.Info("Server started on port 8080")
}
