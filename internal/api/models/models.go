package models

type URLRequest struct {
	URL string `json:"original"`
}

type URLResponse struct {
	ShortURL string `json:"short"`
}

type UpdateURLRequest struct {
	Short    string `json:"short"`
	Original string `json:"original"`
}

type DeleteShortRequest struct {
	Short string `json:"short"`
}
