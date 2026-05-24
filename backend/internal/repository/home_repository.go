package repository

import (
	"context"
	"fmt"

	dtoresponse "blogflow/internal/model/dto/response"
	"blogflow/internal/model/entity"

	"gorm.io/gorm"
)

type homeRepository struct {
	db *gorm.DB
}

func NewHomeRepository(db *gorm.DB) HomeRepository {
	return &homeRepository{db: db}
}

func (repo *homeRepository) GetHome(ctx context.Context) (*dtoresponse.HomeResponse, error) {
	categories, err := repo.loadCategories(ctx)
	if err != nil {
		return nil, err
	}
	latest, err := repo.loadLatest(ctx)
	if err != nil {
		return nil, err
	}
	topics, err := repo.loadTopics(ctx)
	if err != nil {
		return nil, err
	}
	stats, err := repo.loadStats(ctx)
	if err != nil {
		return nil, err
	}

	return &dtoresponse.HomeResponse{
		Hero: dtoresponse.HeroResponse{
			Title:     "在日常里写出温度，在技术里写出锋芒。",
			Desc:      "这里的内容来自数据库：分类、文章、标签与正文都会随着发布持续更新。",
			Pill:      fmt.Sprintf("已收录 %s 篇文章", stats[0].Value),
			CardTitle: "真实内容正在生长",
			CardDesc:  "从写作工作台发布的文章会进入分类页、详情页与首页动态。",
			Bullets:   categoryBullets(categories),
		},
		Featured:  categoryCards(categories),
		Latest:    latest,
		HotTopics: topics,
		Salons: []dtoresponse.SalonResponse{
			{Title: "本周编辑精选", Time: "持续更新"},
			{Title: "作者共写计划", Time: "开放投稿"},
			{Title: "技术复盘专栏", Time: "每周整理"},
		},
		Stats: stats,
		Tools: []dtoresponse.ToolResponse{
			{Tag: "发布", Title: "数据库文章发布", Desc: "写作页发布后会写入 posts、post_tags 和 post_paragraphs。"},
			{Tag: "分类", Title: "栏目自动聚合", Desc: "分类页直接读取数据库分类与文章列表。"},
			{Tag: "详情", Title: "正文结构化存储", Desc: "文章正文按段落存储，详情页按顺序渲染。"},
		},
		Columns: categoryColumns(categories),
	}, nil
}

func (repo *homeRepository) loadCategories(ctx context.Context) ([]entity.Category, error) {
	var categories []entity.Category
	if err := repo.db.WithContext(ctx).Order("id asc").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (repo *homeRepository) loadLatest(ctx context.Context) ([]dtoresponse.LatestResponse, error) {
	var posts []entity.Post
	if err := repo.db.WithContext(ctx).
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("position asc, id asc") }).
		Where("status = ?", "published").
		Order("published_at desc, created_at desc").
		Limit(6).
		Find(&posts).Error; err != nil {
		return nil, err
	}

	latest := make([]dtoresponse.LatestResponse, 0, len(posts))
	for index, post := range posts {
		latest = append(latest, dtoresponse.LatestResponse{
			ID:       post.ID,
			Category: post.CategorySlug,
			Title:    post.Title,
			Author:   post.Author,
			Time:     formatPostTime(post.PublishedAt),
			Excerpt:  post.Excerpt,
			Likes:    128 + index*37,
			Comments: 8 + index*5,
			Cover:    post.Cover,
		})
	}
	return latest, nil
}

func (repo *homeRepository) loadTopics(ctx context.Context) ([]dtoresponse.TopicResponse, error) {
	type row struct {
		Name  string
		Total int64
	}
	var rows []row
	if err := repo.db.WithContext(ctx).
		Model(&entity.PostTag{}).
		Select("name, count(*) as total").
		Group("name").
		Order("total desc, name asc").
		Limit(6).
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	topics := make([]dtoresponse.TopicResponse, 0, len(rows))
	for _, row := range rows {
		topics = append(topics, dtoresponse.TopicResponse{
			Label: row.Name,
			Count: fmt.Sprintf("%d 篇", row.Total),
		})
	}
	return topics, nil
}

func (repo *homeRepository) loadStats(ctx context.Context) ([]dtoresponse.StatResponse, error) {
	var postCount int64
	var categoryCount int64
	var tagCount int64
	if err := repo.db.WithContext(ctx).Model(&entity.Post{}).Where("status = ?", "published").Count(&postCount).Error; err != nil {
		return nil, err
	}
	if err := repo.db.WithContext(ctx).Model(&entity.Category{}).Count(&categoryCount).Error; err != nil {
		return nil, err
	}
	if err := repo.db.WithContext(ctx).Model(&entity.PostTag{}).Distinct("name").Count(&tagCount).Error; err != nil {
		return nil, err
	}

	return []dtoresponse.StatResponse{
		{Value: fmt.Sprintf("%d", postCount), Label: "数据库文章"},
		{Value: fmt.Sprintf("%d", categoryCount), Label: "内容栏目"},
		{Value: fmt.Sprintf("%d", tagCount), Label: "主题标签"},
	}, nil
}

func categoryBullets(categories []entity.Category) []string {
	bullets := make([]string, 0, len(categories))
	for _, category := range categories {
		bullets = append(bullets, category.Label+" · "+category.Desc)
		if len(bullets) == 3 {
			break
		}
	}
	if len(bullets) == 0 {
		return []string{"暂无分类 · 请先在数据库中添加栏目"}
	}
	return bullets
}

func categoryCards(categories []entity.Category) []dtoresponse.CardResponse {
	cards := make([]dtoresponse.CardResponse, 0, len(categories))
	for _, category := range categories {
		cards = append(cards, dtoresponse.CardResponse{
			Tag:   category.Slug,
			Title: category.Label,
			Desc:  category.Desc,
		})
	}
	return cards
}

func categoryColumns(categories []entity.Category) []dtoresponse.ColumnResponse {
	columns := make([]dtoresponse.ColumnResponse, 0, len(categories))
	for _, category := range categories {
		columns = append(columns, dtoresponse.ColumnResponse{
			Tag:   category.Slug,
			Title: category.Label,
			Desc:  category.Desc,
		})
	}
	return columns
}
