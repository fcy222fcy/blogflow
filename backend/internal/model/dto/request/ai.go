package request

type AssistArticleContext struct {
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Excerpt  string   `json:"excerpt"`
	Tags     []string `json:"tags"`
	Content  string   `json:"content"`
}

type AssistRequest struct {
	Action  string               `json:"action" binding:"required"`
	Message string               `json:"message"`
	Article AssistArticleContext `json:"article" binding:"required"`
}
