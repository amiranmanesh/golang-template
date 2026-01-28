package httpkit

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"hubchain/pkg/customerrors"
	"hubchain/pkg/errkit"
	"hubchain/pkg/logger"

	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	neturl "net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/a-sabzian/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.elastic.co/apm"
)

var (
	clientInstance        *http.Client
	clientWithTlsInstance *http.Client
	once                  sync.Once
	HttpMethod            = struct {
		GET    string
		POST   string
		PUT    string
		DELETE string
	}{
		GET:    "GET",
		POST:   "POST",
		PUT:    "PUT",
		DELETE: "DELETE",
	}
)

var serviceCallsCounter = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "total_external_calls",
	Help: "Counts the total number of external api calls",
}, []string{"url", "response_status"})

func init() {
	prometheus.Register(serviceCallsCounter)
}

func getClient() *http.Client {
	once.Do(func() {
		// proxyUrl, err := url.Parse("http://127.0.0.1:8095")
		// if err != nil {
		// 	panic(err)
		// }
		// tr := &http.Transport{
		// 	TLSClientConfig: &tls.Config{InsecureSkipVerify: true, Renegotiation: tls.RenegotiateOnceAsClient}, Proxy: http.ProxyURL(proxyUrl),
		// }

		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true,
				Renegotiation: tls.RenegotiateOnceAsClient},
		}
		clientInstance = &http.Client{Transport: tr, Timeout: 1 * time.Minute}
	})
	return clientInstance
}

func getClientWithTls(tlsConfig *tls.Config) *http.Client {

	if clientWithTlsInstance == nil {

		tr := &http.Transport{
			TLSClientConfig: tlsConfig,
		}

		clientWithTlsInstance = &http.Client{Transport: tr, Timeout: 1 * time.Minute}
		fmt.Printf("\nCreated TLS Clinet %+v", clientWithTlsInstance)
	}
	fmt.Printf("\nreturn %+v", clientWithTlsInstance)
	return clientWithTlsInstance
}

func RequestWithClosures(ctx context.Context, url string, verb string, body interface{}, headers map[string]string, queryParams map[string]string, response interface{}, tlsConfig *tls.Config,
	beforeRequest func(rawRequest string) error, afterRequest func(rawResponse string, statusCode int) error) (string, int, error) {

	payloadStr := ""
	respStr := ""
	statusCode := 0
	defer func() {
		logger.Debug(ctx,
			"http_call_summary",
			fmt.Sprintf(" url: %s ", url),
			fmt.Sprintf(" method: %s ", verb),
			fmt.Sprintf(" request_body: %s ", payloadStr),
			fmt.Sprintf(" response_body: %s ", respStr),
			fmt.Sprintf(" status: %d ", statusCode),
		)
	}()

	// Add the query parameters to the URL.
	parsedURL, err := neturl.Parse(url)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	queryValues := parsedURL.Query()
	for param, value := range queryParams {
		queryValues.Add(param, value)
	}
	parsedURL.RawQuery = queryValues.Encode()
	url = parsedURL.String()
	host := parsedURL.Host

	payload, err := json.Marshal(body)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}
	payloadStr = string(payload)

	payloadBytes := bytes.NewReader(payload)

	err = beforeRequest(string(payload))
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	req, err := http.NewRequestWithContext(ctx, verb, url, payloadBytes)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	for headerTitle, headerValue := range headers {
		req.Header.Set(headerTitle, headerValue)
	}
	if body == nil {
		_ = req.Body.Close()
	}

	tx := apm.TransactionFromContext(ctx)
	var span *apm.Span
	if tx != nil {
		reqName := req.Method + " " + req.Host
		span = tx.StartSpan(reqName, "external.http", apm.SpanFromContext(ctx))
		ctx = apm.ContextWithSpan(ctx, span)
	}

	if span != nil {
		defer span.End()
		span.Context.SetHTTPRequest(req)
		span.Context.SetLabel("request.Body", string(payload))
	}

	var clt *http.Client
	if tlsConfig != nil {
		tr := &http.Transport{
			TLSClientConfig: tlsConfig,
		}
		clt = &http.Client{Transport: tr}
	} else {
		clt = getClient()
	}

	resp, err := clt.Do(req)
	if err != nil {

		if os.IsTimeout(err) {
			serviceCallsCounter.WithLabelValues(host, fmt.Sprintf(" %d", http.StatusRequestTimeout)).Inc()
		}

		err = errkit.EnsureStack(err)

		return "", 0, err
	}
	if resp != nil {
		serviceCallsCounter.WithLabelValues(host, resp.Status).Inc()
	}

	defer resp.Body.Close()

	respBodyRaw, err := io.ReadAll(resp.Body)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	err = afterRequest(string(respBodyRaw), resp.StatusCode)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	respStr = string(respBodyRaw)

	if span != nil {
		span.Context.SetHTTPStatusCode(resp.StatusCode)
		span.Context.SetLabel("request.Response", string(respBodyRaw))
		span.End()
	}

	// todo: fix error handling
	marshalErr := json.Unmarshal(respBodyRaw, &response)
	if marshalErr != nil {
		marshalErr = errkit.EnsureStack(marshalErr)
		return string(respBodyRaw), resp.StatusCode, marshalErr
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusAccepted {
		switch resp.StatusCode {
		case 401:
			err = customerrors.HTTPStatusUnauthorized.New()
			return string(respBodyRaw), resp.StatusCode, err
		case 403:
			err = customerrors.HTTPStatusForbidden.New()
			return string(respBodyRaw), resp.StatusCode, err
		default:
			err = customerrors.HTTPStatusNotOK.New()
			return string(respBodyRaw), resp.StatusCode, err
		}
	}

	return string(respBodyRaw), resp.StatusCode, nil
}

func Request(ctx context.Context, url string, verb string, body interface{}, headers map[string]string, queryParams map[string]string, response interface{}, tlsConfig *tls.Config) (string, int, error) {
	return RequestWithClosures(ctx, url, verb, body, headers, queryParams, response, tlsConfig, func(rawRequest string) error { return nil }, func(rawResponse string, statusCode int) error { return nil })
}

func UrlEncodedRequestWithClosures(ctx context.Context, url string, body map[string]string, headers map[string]string, response interface{}, beforeRequest func(rawRequest string) error, afterRequest func(rawResponse string, statusCode int) error) (string, int, error) {

	payloadStr := ""
	respStr := ""
	statusCode := 0
	defer func() {
		logger.Debug(ctx,
			"http_call_summary",
			fmt.Sprintf(" url: %s ", url),
			fmt.Sprintf(" method: %s ", HttpMethod.POST),
			fmt.Sprintf(" request_body: %s ", payloadStr),
			fmt.Sprintf(" response_body: %s ", respStr),
			fmt.Sprintf(" status: %d", statusCode),
		)
	}()

	// Add the query parameters to the URL.
	parsedURL, err := neturl.Parse(url)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}
	url = parsedURL.String()
	host := parsedURL.Host

	data := neturl.Values{}
	for bodyTitle, bodyValue := range body {
		if len(bodyValue) > 0 {
			data.Set(bodyTitle, bodyValue)
		}

	}

	rawRequest := data.Encode()
	err = beforeRequest(rawRequest)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	req, err := http.NewRequestWithContext(ctx, HttpMethod.POST, url, strings.NewReader(data.Encode()))
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	for headerTitle, headerValue := range headers {
		req.Header.Set(headerTitle, headerValue)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	tx := apm.TransactionFromContext(ctx)
	var span *apm.Span
	if tx != nil {
		reqName := req.Method + " " + req.Host
		span = tx.StartSpan(reqName, "external.http", apm.SpanFromContext(ctx))
		ctx = apm.ContextWithSpan(ctx, span)
	}

	if span != nil {
		defer span.End()
		span.Context.SetHTTPRequest(req)
		span.Context.SetLabel("request.Body", data.Encode())
	}

	payloadStr = data.Encode()

	resp, err := getClient().Do(req)
	if err != nil {

		if os.IsTimeout(err) {
			serviceCallsCounter.WithLabelValues(host, fmt.Sprintf(" %d", http.StatusRequestTimeout)).Inc()
		}

		err = errkit.EnsureStack(err)

		return "", 0, err
	}
	if resp != nil {
		serviceCallsCounter.WithLabelValues(host, resp.Status).Inc()
	}

	defer resp.Body.Close()

	reponseBodyRaw, err := io.ReadAll(resp.Body)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	err = afterRequest(string(reponseBodyRaw), resp.StatusCode)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	respStr = string(reponseBodyRaw)

	if span != nil {
		span.Context.SetHTTPStatusCode(resp.StatusCode)
		span.Context.SetLabel("request.Response", string(reponseBodyRaw))
		span.End()
	}

	// todo: fix error handling
	marshalErr := json.Unmarshal(reponseBodyRaw, &response)
	if marshalErr != nil {
		marshalErr = errkit.EnsureStack(marshalErr)
		return string(reponseBodyRaw), resp.StatusCode, marshalErr
	}

	if resp.StatusCode != 200 {
		err = customerrors.HTTPStatusNotOK.New()
		return string(reponseBodyRaw), resp.StatusCode, err
	}

	return string(reponseBodyRaw), resp.StatusCode, nil
}

func UrlEncodedRequest(ctx context.Context, url string, body map[string]string, headers map[string]string, response interface{}) (string, int, error) {
	return UrlEncodedRequestWithClosures(ctx, url, body, headers, response, func(rawRequest string) error { return nil }, func(rawResponse string, statusCode int) error { return nil })
}

type FileField struct {
	FieldName string
	FileName  string
	FileData  []byte
}

func MultiPartRequest(ctx context.Context, url string, body map[string]interface{}, headers map[string]string, fileData []FileField, response interface{}) (e error) {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	// Add regular form fields to the multipart form
	for key, value := range body {
		if err := writer.WriteField(key, fmt.Sprintf(" %s", value)); err != nil {
			return
		}
	}

	// Iterate over each file and add it to the multipart form
	for _, file := range fileData {
		if len(file.FieldName) == 0 || len(file.FileName) == 0 {
			continue
		}
		part, err := writer.CreateFormFile(file.FieldName, file.FileName)
		if err != nil {
			return
		}
		io.Copy(part, bytes.NewReader(file.FileData))
	}
	writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", url, &buffer)
	if err != nil {
		err = errkit.EnsureStack(err)
		return err
	}

	for headerTitle, headerValue := range headers {
		req.Header.Set(headerTitle, headerValue)
	}
	req.Header.Add("Content-Type", writer.FormDataContentType())
	if body == nil {
		_ = req.Body.Close()
	}

	tx := apm.TransactionFromContext(ctx)
	var span *apm.Span
	if tx != nil {
		reqName := req.Method + " " + req.Host
		span = tx.StartSpan(reqName, "external.http", apm.SpanFromContext(ctx))
		ctx = apm.ContextWithSpan(ctx, span)
	}
	if span != nil {
		defer span.End()
		span.Context.SetHTTPRequest(req)
	}

	resp, err := getClient().Do(req)
	if err != nil {
		err = errkit.EnsureStack(err)
		return err
	}
	defer resp.Body.Close()

	jsonDataFromHttp, err := io.ReadAll(resp.Body)
	if err != nil {
		err = errkit.EnsureStack(err)
		return err
	}

	logger.Debug(ctx, "response: "+string(jsonDataFromHttp))
	_ = resp.StatusCode

	if span != nil {
		span.Context.SetHTTPStatusCode(resp.StatusCode)
		span.Context.SetLabel("request.Response", string(jsonDataFromHttp))
		span.End()
	}

	// todo: fix error handling
	marshalErr := json.Unmarshal(jsonDataFromHttp, &response)
	if marshalErr != nil {
		err = errkit.EnsureStack(err)
		return marshalErr
	}

	if resp.StatusCode != 200 {
		err = errors.New("resp.StatusCode != 200")
		return
	}

	return nil
}

func FormDataRequestWithClosures(
	ctx context.Context,
	url string,
	form map[string]string,
	headers map[string]string,
	response interface{},
	beforeRequest func(rawRequest string) error,
	afterRequest func(rawResponse string, statusCode int) error,
) (string, int, error) {

	payloadStr := ""
	respStr := ""
	statusCode := 0
	defer func() {
		logger.Debug(ctx,
			"http_call_summary",
			fmt.Sprintf(" url: %s ", url),
			fmt.Sprintf(" method: %s ", HttpMethod.POST),
			fmt.Sprintf(" request_body: %s ", payloadStr),
			fmt.Sprintf(" response_body: %s ", respStr),
			fmt.Sprintf(" status: %d ", statusCode),
		)
	}()

	// Add the query parameters to the URL.
	parsedURL, err := neturl.Parse(url)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}
	// url = parsedURL.String()
	host := parsedURL.Host

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// build a readable raw form for logging/callbacks
	var kvPairs []string
	for k, v := range form {
		if err := writer.WriteField(k, v); err != nil {
			err = errkit.EnsureStack(err)
			return "", 0, err
		}
		kvPairs = append(kvPairs, fmt.Sprintf(`%s="%s"`, k, v))
	}
	_ = writer.Close()

	rawForLog := strings.Join(kvPairs, "&")
	if err := beforeRequest(rawForLog); err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	req, err := http.NewRequestWithContext(ctx, HttpMethod.POST, url, &buf)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}

	// copy headers, but enforce correct multipart content-type (with boundary)
	for k, v := range headers {
		// don't carry over any stale content-type; writer will set the right boundary
		if strings.ToLower(k) == "content-type" {
			continue
		}
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// APM span
	tx := apm.TransactionFromContext(ctx)
	var span *apm.Span
	if tx != nil {
		span = tx.StartSpan(req.Method+" "+req.Host, "external.http", apm.SpanFromContext(ctx))
		ctx = apm.ContextWithSpan(ctx, span)
	}
	if span != nil {
		defer span.End()
		span.Context.SetHTTPRequest(req)
		span.Context.SetLabel("request.Body", rawForLog)
	}

	payloadStr = rawForLog

	clt := getClient()
	resp, err := clt.Do(req)
	if err != nil {
		if os.IsTimeout(err) {
			serviceCallsCounter.WithLabelValues(host, fmt.Sprintf(" %d", http.StatusRequestTimeout)).Inc()
		}
		err = errkit.EnsureStack(err)
		return "", 0, err
	}
	if resp != nil {
		serviceCallsCounter.WithLabelValues(host, resp.Status).Inc()
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		err = errkit.EnsureStack(err)
		return "", 0, err
	}
	rawResp := string(respBytes)

	if err := afterRequest(rawResp, resp.StatusCode); err != nil {
		err = errkit.EnsureStack(err)
		return rawResp, resp.StatusCode, err
	}

	respStr = rawResp

	if span != nil {
		span.Context.SetHTTPStatusCode(resp.StatusCode)
		span.Context.SetLabel("request.Response", rawResp)
	}

	// decode JSON body
	if unmarshalErr := json.Unmarshal(respBytes, &response); unmarshalErr != nil {
		unmarshalErr = errkit.EnsureStack(unmarshalErr)
		return rawResp, resp.StatusCode, unmarshalErr
	}

	// status handling (like HttpRequest)
	if resp.StatusCode != http.StatusOK {
		var cerr error
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			cerr = customerrors.HTTPStatusUnauthorized.New()
		case http.StatusForbidden:
			cerr = customerrors.HTTPStatusForbidden.New()
		default:
			cerr = customerrors.HTTPStatusNotOK.New()
		}
		return rawResp, resp.StatusCode, cerr
	}

	return rawResp, resp.StatusCode, nil
}

func FormDataRequest(
	ctx context.Context,
	url string,
	form map[string]string,
	headers map[string]string,
	response interface{},
) (string, int, error) {
	return FormDataRequestWithClosures(
		ctx, url, form, headers, response,
		func(string) error { return nil },
		func(string, int) error { return nil },
	)
}
