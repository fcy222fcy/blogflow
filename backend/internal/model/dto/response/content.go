package response

type CategoryResponse struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Desc  string `json:"desc"`
}

type PostSummaryResponse struct {
	ID       string   `json:"id"`
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Time     string   `json:"time"`
	Excerpt  string   `json:"excerpt"`
	Cover    string   `json:"cover"`
	Tags     []string `json:"tags"`
}

type PostDetailResponse struct {
	ID       string   `json:"id"`
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Time     string   `json:"time"`
	Excerpt  string   `json:"excerpt"`
	Cover    string   `json:"cover"`
	Tags     []string `json:"tags"`
	Content  []string `json:"content"`
}
