package search

type Item struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Tags  []string `json:"tags"`
}