package handler

type AttachmentInput struct {
	MessagePathInput
	AttachmentID string `path:"attachmentId" format:"uuid"`
	Inline       bool   `query:"inline" doc:"Show the attachment in the browser instead of downloading it when its content is a raster image, PDF, audio, video or UTF-8 text; text, including HTML and SVG, is always served as text/plain"`
}

type RawOutput struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	ContentTypeOptions string `header:"X-Content-Type-Options"`
	CacheControl       string `header:"Cache-Control"`
	Policy             string `header:"Content-Security-Policy"`
	ReferrerPolicy     string `header:"Referrer-Policy"`
	Body               []byte
}

type ImageProxyInput struct {
	URL     string `query:"url" required:"true" maxLength:"2048" doc:"The remote image address, http or https"`
	Message string `query:"message" required:"true" format:"uuid" doc:"The message that references the image"`
}
