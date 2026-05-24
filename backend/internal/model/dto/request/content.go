package request

type CreatePostRequest struct {
	CategorySlug string   `json:"category"`
	Title        string   `json:"title"`
	Excerpt      string   `json:"excerpt"`
	Cover        string   `json:"cover"`
	Tags         []string `json:"tags"`
	Content      []string `json:"content"`
}
