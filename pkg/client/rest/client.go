package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"strings"
)

// Interface captures the set of operations for generically interacting with SoundCloud REST apis.
type Interface interface {
	Get() *Request
	Post() *Request
	Put() *Request
	Delete() *Request
	Verb(verb string) *Request
}

// RESTClient imposes common SoundCloud API conventions on a set of resource paths.
type RESTClient struct {
	base     *url.URL
	client   *http.Client
	token    string
	clientID string
}

// NewRESTClient creates a new RESTClient.
func NewRESTClient(baseURL *url.URL, token string, clientID string, client *http.Client) (*RESTClient, error) {
	if client == nil {
		client = http.DefaultClient
	}
	return &RESTClient{
		base:     baseURL,
		client:   client,
		token:    token,
		clientID: clientID,
	}, nil
}

// Verb begins a request with a verb (GET, POST, PUT, DELETE).
func (c *RESTClient) Verb(verb string) *Request {
	return NewRequest(c.client, verb, c.base, c.token, c.clientID)
}

// Post begins a POST request.
func (c *RESTClient) Post() *Request {
	return c.Verb("POST")
}

// Put begins a PUT request.
func (c *RESTClient) Put() *Request {
	return c.Verb("PUT")
}

// Get begins a GET request.
func (c *RESTClient) Get() *Request {
	return c.Verb("GET")
}

// Delete begins a DELETE request.
func (c *RESTClient) Delete() *Request {
	return c.Verb("DELETE")
}

// Request allows for building up a request to a server in a chained fashion.
type Request struct {
	client   *http.Client
	verb     string
	baseURL  *url.URL
	token    string
	clientID string

	pathPrefix string
	subpath    string
	params     url.Values
	formParams url.Values
	files      map[string]fileInfo
	headers    http.Header

	body interface{}
	err  error
}

type fileInfo struct {
	filename string
	reader   io.Reader
}

// NewRequest creates a new Request.
func NewRequest(client *http.Client, verb string, baseURL *url.URL, token string, clientID string) *Request {
	return &Request{
		client:     client,
		verb:       verb,
		baseURL:    baseURL,
		token:      token,
		clientID:   clientID,
		params:     make(url.Values),
		formParams: make(url.Values),
		files:      make(map[string]fileInfo),
		headers:    make(http.Header),
	}
}

// Prefix adds segments to the relative path.
func (r *Request) Prefix(segments ...string) *Request {
	if r.err != nil {
		return r
	}
	r.pathPrefix = path.Join(r.pathPrefix, path.Join(segments...))
	return r
}

// Resource sets the resource to access.
func (r *Request) Resource(resource string) *Request {
	if r.err != nil {
		return r
	}
	if len(r.subpath) == 0 {
		r.subpath = resource
	} else {
		r.subpath = path.Join(r.subpath, resource)
	}
	return r
}

// Name sets the name of the resource to access.
func (r *Request) Name(resourceName string) *Request {
	if r.err != nil {
		return r
	}
	if len(resourceName) == 0 {
		r.err = fmt.Errorf("resource name may not be empty")
		return r
	}
	if len(r.subpath) == 0 {
		r.subpath = resourceName
	} else {
		r.subpath = path.Join(r.subpath, resourceName)
	}
	return r
}

// Param adds a query parameter.
func (r *Request) Param(paramName, s string) *Request {
	if r.err != nil {
		return r
	}
	r.params.Add(paramName, s)
	return r
}

// FormParam adds a form parameter.
func (r *Request) FormParam(paramName, s string) *Request {
	if r.err != nil {
		return r
	}
	r.formParams.Add(paramName, s)
	return r
}

// FileParam adds a file parameter.
func (r *Request) FileParam(paramName, filename string, reader io.Reader) *Request {
	if r.err != nil {
		return r
	}
	r.files[paramName] = fileInfo{
		filename: filename,
		reader:   reader,
	}
	return r
}

// Body sets the body of the request.
func (r *Request) Body(obj interface{}) *Request {
	if r.err != nil {
		return r
	}
	r.body = obj
	return r
}

// Do formats and executes the request.
func (r *Request) Do(ctx context.Context) Result {
	if r.err != nil {
		return Result{err: r.err}
	}

	url := *r.baseURL
	url.Path = path.Join(url.Path, r.pathPrefix, r.subpath)
	url.RawQuery = r.params.Encode()

	var bodyReader io.Reader
	var contentType string

	// Handle Multipart
	if len(r.files) > 0 {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		for key, file := range r.files {
			part, err := writer.CreateFormFile(key, file.filename)
			if err != nil {
				return Result{err: err}
			}
			if _, err := io.Copy(part, file.reader); err != nil {
				return Result{err: err}
			}
		}

		for key, values := range r.formParams {
			for _, value := range values {
				if err := writer.WriteField(key, value); err != nil {
					return Result{err: err}
				}
			}
		}

		if err := writer.Close(); err != nil {
			return Result{err: err}
		}
		bodyReader = body
		contentType = writer.FormDataContentType()

	} else if r.body != nil {
		data, err := json.Marshal(r.body)
		if err != nil {
			return Result{err: err}
		}
		bodyReader = bytes.NewReader(data)
		contentType = "application/json"
	} else if len(r.formParams) > 0 {
		bodyReader = strings.NewReader(r.formParams.Encode())
		contentType = "application/x-www-form-urlencoded"
	}

	req, err := http.NewRequestWithContext(ctx, r.verb, url.String(), bodyReader)
	if err != nil {
		return Result{err: err}
	}

	req.Header = r.headers
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if r.token != "" {
		req.Header.Set("Authorization", "OAuth "+r.token)
	}
	if r.clientID != "" {
		req.Header.Set("Client-ID", r.clientID)
	}
	req.Header.Set("Accept", "application/json; charset=utf-8")

	resp, err := r.client.Do(req)
	if err != nil {
		return Result{err: err}
	}

	return Result{body: resp.Body, statusCode: resp.StatusCode, contentType: resp.Header.Get("Content-Type")}
}

// maxErrorBodyBytes caps how much of a failed response body is interpolated
// into the error string.
//
// Unlike the OAuth token endpoint — whose body is a bag of credentials and is
// therefore never interpolated at all, see auth.TokenError — a SoundCloud API
// error body is the operator's primary diagnostic: a 422's errors[] array names
// exactly which field it rejected. So it is kept. What is not kept is an
// unbounded amount of it: a caller's errors travel into logs, into traces
// exported to a third party, and into anything persisted or shown to users, and
// a response from a misbehaving proxy (an HTML error page, a request echo) can
// be arbitrarily large. The reported byte count is always the true length, so a
// truncated message still says how much there was.
const maxErrorBodyBytes = 4 << 10

func clampErrorBody(b []byte) string {
	if len(b) <= maxErrorBodyBytes {
		return string(b)
	}
	return string(b[:maxErrorBodyBytes]) + "… (truncated)"
}

// Result contains the result of calling Request.Do().
type Result struct {
	body        io.ReadCloser
	statusCode  int
	contentType string
	err         error
}

// Into unmarshals the response into obj.
func (r Result) Into(obj interface{}) error {
	if r.err != nil {
		return r.err
	}
	defer r.body.Close()

	if r.statusCode < 200 || r.statusCode > 299 {
		bodyBytes, _ := io.ReadAll(r.body)
		return fmt.Errorf("request failed with status %d (body %d bytes): %s",
			r.statusCode, len(bodyBytes), clampErrorBody(bodyBytes))
	}

	decoder := json.NewDecoder(r.body)
	return decoder.Decode(obj)
}

// Error returns the error executing the request, nil if no error occurred.
// It drains and closes the response body so connections are properly released.
func (r Result) Error() error {
	if r.err != nil {
		return r.err
	}
	if r.body != nil {
		_, _ = io.Copy(io.Discard, r.body)
		_ = r.body.Close()
	}
	if r.statusCode < 200 || r.statusCode > 299 {
		return fmt.Errorf("request failed with status %d", r.statusCode)
	}
	return nil
}
