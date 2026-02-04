package utils

import (
	"bytes"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/utils/request"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/exp/rand"
)

func IsVideoURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return true
}

func IsImageURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	ext := strings.ToLower(filepath.Ext(u.Path))
	imageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp"}
	for _, imgExt := range imageExtensions {
		if ext == imgExt {
			return true
		}
	}

	return true
}

func GenUsernameFromSsoID(uid string) string {
	return fmt.Sprintf("%s", strings.ReplaceAll(uid, "-", ""))
}

func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func StringToInt64(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error converting string to int64: %v", err)
	}
	return value, nil
}

func BuildQueryParams(data map[string][]string) string {
	query := url.Values{}
	for key, values := range data {
		for _, v := range values {
			query.Add(key, v)
		}
	}
	return query.Encode()
}

func InterfaceToString(v interface{}) string {
	if v == nil {
		return ""
	}

	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	case fmt.Stringer:
		return val.String()
	default:
		return fmt.Sprintf("%v", val) // fallback
	}
}

func Request(method, url string, body []byte, headers map[string]string) (int, []byte, error) {
	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewBuffer(body)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return http.StatusBadRequest, nil, err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := global.Http.Do(req)
	if err != nil {
		return http.StatusBadRequest, nil, err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return http.StatusBadRequest, nil, err
	}

	var requestErr error
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		requestErr = fmt.Errorf("request failed with status: %s", resp.Status)
	}

	return resp.StatusCode, responseBody, requestErr
}
func GetPaginationLimit(params *model.PaginationRequest) string {
	if params.Limit != nil {
		return fmt.Sprintf("%d", *params.Limit)
	}
	return "1000"
}

func GetPaginationOffset(params *model.PaginationRequest) string {
	if params.Page != nil && params.Limit != nil {
		result := (*params.Page - 1) * *params.Limit
		return fmt.Sprintf("%d", result)
	}
	return "0"
}
func ConvertTo[T any](v any) (T, error) {
	var result T
	data, err := json.Marshal(v)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}

func StructToMap(data interface{}) map[string]any {
	result := make(map[string]any)
	bytes, err := json.Marshal(data)
	if err != nil {
		return result
	}
	_ = json.Unmarshal(bytes, &result)
	return result
}

func GetLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return "unknown"
}

func ToSlice[T comparable](m map[T]struct{}) []T {
	out := make([]T, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func Find[T any](items []T, predicate func(T) bool) (T, bool) {
	var zero T
	for _, item := range items {
		if predicate(item) {
			return item, true
		}
	}
	return zero, false
}

func Filter[T any](items []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, item := range items {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

func ContainsAllBy[T any, K comparable](parentList, childList []T, extractKey func(T) K) bool { // object with object
	parentMap := make(map[K]struct{}, len(parentList))

	for _, item := range parentList {
		key := extractKey(item)
		parentMap[key] = struct{}{}
	}

	for _, item := range childList {
		key := extractKey(item)
		if _, ok := parentMap[key]; !ok {
			return false
		}
	}

	return true
}

func ContainsAllKeys[T any, K comparable](parentList []T, childList []K, extractKey func(T) K) bool { // object with key
	parentMap := make(map[K]struct{}, len(parentList))

	for _, item := range parentList {
		key := extractKey(item)
		parentMap[key] = struct{}{}
	}

	for _, key := range childList {
		if _, ok := parentMap[key]; !ok {
			return false
		}
	}

	return true
}

func ExistingObjects[T any, K comparable](parentList []T, childList []K, extractKey func(T) K) []T {
	parentMap := make(map[K]T, len(parentList))

	for _, item := range parentList {
		key := extractKey(item)
		parentMap[key] = item
	}

	var existing []T
	for _, key := range childList {
		if obj, ok := parentMap[key]; ok {
			existing = append(existing, obj)
		}
	}

	return existing
}

func ToUUID(value interface{}) uuid.UUID {
	var (
		u   uuid.UUID
		err error
	)

	switch v := value.(type) {
	case uuid.UUID:
		u = v
	case string:
		u, err = uuid.Parse(v)
	case []byte:
		u, err = uuid.ParseBytes(v)
	default:
		err = fmt.Errorf("unsupported type: %T", v)
	}

	if err != nil {
		return uuid.Nil
	}

	return u
}

func BuildNestedParams(params map[string][]string, prefix, mode string, data map[string]interface{}) {
	for key, value := range data {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "][" + key
		}

		switch v := value.(type) {
		case string:
			// mode quyết định toán tử
			operator := "_eq"
			if mode == "search" {
				operator = "_icontains"
			}
			params[fmt.Sprintf("filter[%s][%s]", fullKey, operator)] = []string{v}

		case []string:
			params[fmt.Sprintf("filter[%s][_in]", fullKey)] = v

		case map[string]interface{}:
			BuildNestedParams(params, fullKey, mode, v)

		default:
			fmt.Printf("Unsupported type for key %s: %v\n", fullKey, reflect.TypeOf(v))
		}
	}
}

func ToRawMessage[T any](v T) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func HexRandom(size int) string {
	rand.Seed(uint64(time.Now().UnixNano())) // Seed the random number generator
	result := make([]string, size)
	for i := 0; i < size; i++ {
		// Generate a random number between 0 and 15 (inclusive)
		num := rand.Intn(16)
		// Convert the number to hexadecimal (base 16)
		result[i] = strconv.FormatInt(int64(num), 16)
	}
	//join array to string
	hexString := strings.Join(result, "")
	// Join the array of strings into a single string and return it in uppercase
	return strings.ToUpper(hexString) // Join automatically as hex values
}

func RecoverPanic(errChan chan error) {
	if r := recover(); r != nil {
		errChan <- fmt.Errorf("panic: %v", r)
	}
}

func GetSemesterYear(semesterYearSlug string) (string, string) {
	semesterYear := strings.Split(semesterYearSlug, "_")

	semester := semesterYear[0]
	year1 := semesterYear[1]
	year2 := semesterYear[2]
	year := fmt.Sprintf("%s_%s", year1, year2)

	return semester, year
}

// ValidateBase64Size  checks if the base64 string is within the size limit
func ValidateBase64Size(base64Str string, maxSizeKB int) bool {
	if len(base64Str) == 0 {
		return true
	}
	estimatedSize := (len(base64Str) * 3) / 4
	return estimatedSize <= maxSizeKB*1024
}

func IsValidFileType(filename string, allowFile string) bool {
	allowedMediaTypes := []string{"mp4", "webm", "jpg", "jpeg", "png", "webp", "gif"}

	switch allowFile {
	case "video":
		allowedMediaTypes = []string{"mp4", "webm"}
	case "image":
		allowedMediaTypes = []string{"jpg", "jpeg", "png", "webp", "gif"}
	case "audio":
		allowedMediaTypes = []string{"mp3", "wav", "ogg", "webm"}
	}
	ext := strings.ToLower(filepath.Ext(filename))
	for _, t := range allowedMediaTypes {
		if ext == "."+strings.ToLower(t) {
			return true
		}
	}
	return false
}

func ValidateBase64Audio(base64Str string) (string, error) {
	if len(base64Str) == 0 {
		return "", nil
	}

	var data string
	var contentType string

	if strings.Contains(base64Str, ",") {
		parts := strings.Split(base64Str, ",")
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid base64 format")
		}
		header := parts[0]
		data = parts[1]

		if strings.HasPrefix(header, "data:") && strings.Contains(header, ";base64") {
			contentType = header[5:strings.Index(header, ";base64")]
		}
	} else {
		data = base64Str
		contentType = "audio/mpeg"
	}

	validAudioTypes := map[string]string{
		"audio/mpeg":  ".mp3",
		"audio/wav":   ".wav",
		"audio/wave":  ".wav",
		"audio/x-wav": ".wav",
		"audio/ogg":   ".ogg",
		"audio/webm":  ".webm",
		"audio/mp3":   ".mp3",
	}

	if _, isValid := validAudioTypes[contentType]; !isValid {
		return "", fmt.Errorf("unsupported audio format: %s", contentType)
	}

	_, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", fmt.Errorf("invalid base64 encoding: %w", err)
	}

	return contentType, nil
}

// MakeHTTPRequest makes an HTTP request using the internal request utility
func MakeHTTPRequest(req request.RequestInternal, basicAuth string) (interface{}, error) {
	return request.CallHttpWithInternal(req, basicAuth)
}

// UnmarshalResponse unmarshals response data from interface{} to target struct
func UnmarshalResponse(data interface{}, target interface{}) error {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal response data: %w", err)
	}

	if err := json.Unmarshal(dataBytes, target); err != nil {
		return fmt.Errorf("failed to unmarshal to target: %w", err)
	}

	return nil
}

// BuildURL builds a URL with query parameters
func BuildURL(baseURL, endpoint string, params map[string]string) string {
	var sb strings.Builder
	sb.Grow(len(baseURL) + len(endpoint) + 100)
	sb.WriteString(baseURL)
	sb.WriteString(endpoint)

	if len(params) > 0 {
		sb.WriteString("?")
		first := true
		for key, value := range params {
			if !first {
				sb.WriteString("&")
			}
			sb.WriteString(key)
			sb.WriteString("=")
			sb.WriteString(value)
			first = false
		}
	}

	return sb.String()
}
