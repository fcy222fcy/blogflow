package response

type HeroResponse struct {
	Title     string   `json:"title"`
	Desc      string   `json:"desc"`
	Pill      string   `json:"pill"`
	CardTitle string   `json:"cardTitle"`
	CardDesc  string   `json:"cardDesc"`
	Bullets   []string `json:"bullets"`
}

type CardResponse struct {
	Tag   string `json:"tag"`
	Title string `json:"title"`
	Desc  string `json:"desc"`
}

type LatestResponse struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Time     string `json:"time"`
	Excerpt  string `json:"excerpt"`
	Likes    int    `json:"likes"`
	Comments int    `json:"comments"`
	Cover    string `json:"cover"`
}

type TopicResponse struct {
	Label string `json:"label"`
	Count string `json:"count"`
}

type SalonResponse struct {
	Title string `json:"title"`
	Time  string `json:"time"`
}

type StatResponse struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type ToolResponse struct {
	Tag   string `json:"tag"`
	Title string `json:"title"`
	Desc  string `json:"desc"`
}

type ColumnResponse struct {
	Tag   string `json:"tag"`
	Title string `json:"title"`
	Desc  string `json:"desc"`
}

type HomeResponse struct {
	Hero      HeroResponse     `json:"hero"`
	Featured  []CardResponse   `json:"featured"`
	Latest    []LatestResponse `json:"latest"`
	HotTopics []TopicResponse  `json:"hotTopics"`
	Salons    []SalonResponse  `json:"salons"`
	Stats     []StatResponse   `json:"stats"`
	Tools     []ToolResponse   `json:"tools"`
	Columns   []ColumnResponse `json:"columns"`
}
