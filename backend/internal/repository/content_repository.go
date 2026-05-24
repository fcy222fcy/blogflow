package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
	"blogflow/internal/model/entity"
	bizerrors "blogflow/pkg/errors"

	"gorm.io/gorm"
)

type contentReader interface {
	ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error)
	ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error)
	GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error)
	CreatePost(ctx context.Context, req dtorequest.CreatePostRequest, author string) (*dtoresponse.PostDetailResponse, error)
}

type contentRepository struct {
	reader contentReader
}

type gormContentReader struct {
	db *gorm.DB
}

func NewContentRepository(db *gorm.DB) ContentRepository {
	var reader contentReader
	if db != nil {
		reader = &gormContentReader{db: db}
	}
	return &contentRepository{reader: reader}
}

var seededCategories = []dtoresponse.CategoryResponse{
	{Slug: "tech", Label: "技术专栏", Desc: "系统设计、性能优化、工程实践与产品思考。"},
	{Slug: "life", Label: "生活感悟", Desc: "记录日常、城市观察与情绪归档。"},
	{Slug: "poem", Label: "诗词意象", Desc: "古今诗词、意象练习与语言节奏。"},
	{Slug: "events", Label: "创作", Desc: "写作计划、主题共创与线上沙龙。"},
	{Slug: "about", Label: "关于", Desc: "平台愿景、作者生态与写作倡议。"},
}

var seededPosts = []dtoresponse.PostDetailResponse{
	{
		ID:       "p1",
		Category: "life",
		Title:    "把慢生活写成一封信",
		Author:   "林若安",
		Time:     "2026-04-07 09:30",
		Excerpt:  "在周末的咖啡馆里，我学会了把情绪拆成小段落，然后轻轻放下。",
		Cover:    "cover-a",
		Tags:     []string{"慢生活", "情绪整理", "咖啡馆"},
		Content: []string{
			"我在窗边坐下的时候，城市还没完全醒来。杯子里的咖啡刚好能遮住指尖的寒意。",
			"写作开始之前，我把今天的情绪拆成三件小事：迟到的地铁、午后的光线、朋友的消息。",
			"每一件小事都是一个短句，它们组成了今天最诚实的段落。",
		},
	},
}

func (repo *contentRepository) ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error) {
	if repo.reader != nil {
		categories, err := repo.reader.ListCategories(ctx)
		if err == nil && len(categories) > 0 {
			return categories, nil
		}
	}

	return seededCategories, nil
}

func (repo *contentRepository) ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error) {
	if repo.reader != nil {
		posts, err := repo.reader.ListPostsByCategory(ctx, slug)
		if err == nil && len(posts) > 0 {
			return posts, nil
		}
	}

	posts := make([]dtoresponse.PostSummaryResponse, 0)
	for _, post := range seededPosts {
		if post.Category == slug {
			posts = append(posts, toPostSummary(post))
		}
	}
	return posts, nil
}

func (repo *contentRepository) GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error) {
	if repo.reader != nil {
		post, err := repo.reader.GetPost(ctx, id)
		if err == nil && post != nil {
			return post, nil
		}
	}

	for _, post := range seededPosts {
		if post.ID == id {
			result := post
			return &result, nil
		}
	}
	return nil, bizerrors.New(bizerrors.CodeNotFound, "文章不存在")
}

func (repo *contentRepository) CreatePost(ctx context.Context, req dtorequest.CreatePostRequest, author string) (*dtoresponse.PostDetailResponse, error) {
	if repo.reader == nil {
		return nil, bizerrors.New(bizerrors.CodeServerError, "database is required")
	}
	return repo.reader.CreatePost(ctx, req, author)
}

func (reader *gormContentReader) ListCategories(ctx context.Context) ([]dtoresponse.CategoryResponse, error) {
	var rows []entity.Category
	if err := reader.db.WithContext(ctx).Order("id asc").Find(&rows).Error; err != nil {
		return nil, err
	}

	categories := make([]dtoresponse.CategoryResponse, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, dtoresponse.CategoryResponse{
			Slug:  row.Slug,
			Label: row.Label,
			Desc:  row.Desc,
		})
	}
	return categories, nil
}

func (reader *gormContentReader) ListPostsByCategory(ctx context.Context, slug string) ([]dtoresponse.PostSummaryResponse, error) {
	var rows []entity.Post
	if err := reader.db.WithContext(ctx).
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("position asc, id asc") }).
		Where("category_slug = ? AND status = ?", slug, "published").
		Order("published_at desc, created_at desc").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	posts := make([]dtoresponse.PostSummaryResponse, 0, len(rows))
	for _, row := range rows {
		posts = append(posts, entityPostToSummary(row))
	}
	return posts, nil
}

func (reader *gormContentReader) GetPost(ctx context.Context, id string) (*dtoresponse.PostDetailResponse, error) {
	var row entity.Post
	err := reader.db.WithContext(ctx).
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("position asc, id asc") }).
		Preload("Paragraphs", func(db *gorm.DB) *gorm.DB { return db.Order("position asc, id asc") }).
		Where("id = ? AND status = ?", id, "published").
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	detail := dtoresponse.PostDetailResponse{
		ID:       row.ID,
		Category: row.CategorySlug,
		Title:    row.Title,
		Author:   row.Author,
		Time:     formatPostTime(row.PublishedAt),
		Excerpt:  row.Excerpt,
		Cover:    row.Cover,
		Tags:     entityTagsToStrings(row.Tags),
		Content:  entityParagraphsToStrings(row.Paragraphs),
	}
	return &detail, nil
}

func (reader *gormContentReader) CreatePost(ctx context.Context, req dtorequest.CreatePostRequest, author string) (*dtoresponse.PostDetailResponse, error) {
	now := time.Now()
	postID := fmt.Sprintf("p%d", now.UnixNano())
	post := entity.Post{
		ID:           postID,
		CategorySlug: req.CategorySlug,
		Title:        req.Title,
		Author:       author,
		PublishedAt:  &now,
		Excerpt:      req.Excerpt,
		Cover:        req.Cover,
		Status:       "published",
	}

	err := reader.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&post).Error; err != nil {
			return err
		}
		for index, tag := range req.Tags {
			if err := tx.Create(&entity.PostTag{PostID: postID, Name: tag, Position: index + 1}).Error; err != nil {
				return err
			}
		}
		for index, paragraph := range req.Content {
			if err := tx.Create(&entity.PostParagraph{PostID: postID, Body: paragraph, Position: index + 1}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &dtoresponse.PostDetailResponse{
		ID:       postID,
		Category: req.CategorySlug,
		Title:    req.Title,
		Author:   author,
		Time:     formatPostTime(&now),
		Excerpt:  req.Excerpt,
		Cover:    req.Cover,
		Tags:     req.Tags,
		Content:  req.Content,
	}, nil
}

func entityPostToSummary(post entity.Post) dtoresponse.PostSummaryResponse {
	return dtoresponse.PostSummaryResponse{
		ID:       post.ID,
		Category: post.CategorySlug,
		Title:    post.Title,
		Author:   post.Author,
		Time:     formatPostTime(post.PublishedAt),
		Excerpt:  post.Excerpt,
		Cover:    post.Cover,
		Tags:     entityTagsToStrings(post.Tags),
	}
}

func entityTagsToStrings(tags []entity.PostTag) []string {
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		result = append(result, tag.Name)
	}
	return result
}

func entityParagraphsToStrings(paragraphs []entity.PostParagraph) []string {
	result := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		result = append(result, paragraph.Body)
	}
	return result
}

func formatPostTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02 15:04")
}

func toPostSummary(post dtoresponse.PostDetailResponse) dtoresponse.PostSummaryResponse {
	return dtoresponse.PostSummaryResponse{
		ID:       post.ID,
		Category: post.Category,
		Title:    post.Title,
		Author:   post.Author,
		Time:     post.Time,
		Excerpt:  post.Excerpt,
		Cover:    post.Cover,
		Tags:     post.Tags,
	}
}
