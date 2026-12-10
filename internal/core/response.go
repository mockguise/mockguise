package core

// ResponseDefinition describes the configured response for a matched stub.
type ResponseDefinition struct {
	Status     int
	Headers    map[string]string
	Body       string
	BodyBase64 string
	Template   bool
}

// RenderedResponse is the concrete response produced by a ResponseBuilder.
type RenderedResponse struct {
	Status  int
	Headers map[string]string
	Body    []byte
}
