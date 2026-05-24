package seed

import (
	"context"
	"fmt"
	"time"

	"blogflow/internal/model/entity"
	"blogflow/pkg/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Content struct {
	Categories []Category
	Posts      []Post
}

type Category struct {
	Slug  string
	Label string
	Desc  string
}

type Post struct {
	ID           string
	CategorySlug string
	Title        string
	Author       string
	PublishedAt  time.Time
	Excerpt      string
	Cover        string
	Tags         []string
	Content      []string
}

type Summary struct {
	Categories int
	Posts      int
}

func CommunityContent() Content {
	return Content{
		Categories: []Category{
			{Slug: "tech", Label: "技术专栏", Desc: "社区成员分享工程实践、架构复盘、性能优化与工具链经验。"},
			{Slug: "life", Label: "生活观察", Desc: "记录城市、职业、家庭与日常经验里的真实细节。"},
			{Slug: "poem", Label: "诗词与文本", Desc: "围绕诗词、短句、书评和语言练习展开共读与创作。"},
			{Slug: "events", Label: "社区活动", Desc: "发布主题共写、线上沙龙、读书会和创作者招募。"},
			{Slug: "about", Label: "关于社区", Desc: "介绍社区规则、编辑计划、投稿方向与协作方式。"},
		},
		Posts: []Post{
			{
				ID:           "community-tech-cache-review",
				CategorySlug: "tech",
				Title:        "一次社区编辑台的缓存治理复盘",
				Author:       "智笔工程小组",
				PublishedAt:  time.Date(2026, 5, 8, 20, 30, 0, 0, time.Local),
				Excerpt:      "从首页热点内容到详情页读取链路，社区工程小组整理了一次缓存策略调整的全过程。",
				Cover:        "cover-b",
				Tags:         []string{"缓存", "稳定性", "工程复盘"},
				Content: []string{
					"这次调整开始于一个很具体的问题：主题活动上线后，首页和分类页在短时间内承受了比平时高得多的访问量。",
					"我们没有急着增加复杂组件，而是先把读取链路拆成首页聚合、分类列表和文章详情三个场景，分别设置缓存时间和失效策略。",
					"最终方案保留了数据库作为唯一内容来源，同时让高频页面拥有更稳定的响应时间。复盘后，我们也把监控指标和发布检查写进了团队清单。",
				},
			},
			{
				ID:           "community-tech-observability-notes",
				CategorySlug: "tech",
				Title:        "把一次接口联调变成可复用的观测清单",
				Author:       "周行",
				PublishedAt:  time.Date(2026, 5, 7, 19, 10, 0, 0, time.Local),
				Excerpt:      "联调不只是把接口跑通，更重要的是把状态码、日志、数据边界和回滚路径说清楚。",
				Cover:        "cover-b",
				Tags:         []string{"接口联调", "可观测性", "团队协作"},
				Content: []string{
					"过去我们常把联调当成一个临时动作，只要页面能展示数据，就默认这件事已经结束。",
					"这次社区发布流程改造时，我们把每个接口都补上了请求样例、失败样例、日志关键字和页面兜底表现。",
					"清单本身并不复杂，但它让前端、后端和内容运营可以对着同一份事实讨论问题，而不是各自猜测。",
				},
			},
			{
				ID:           "community-life-city-walk",
				CategorySlug: "life",
				Title:        "周末城市观察：一条街如何变成共同话题",
				Author:       "温晴",
				PublishedAt:  time.Date(2026, 5, 6, 9, 20, 0, 0, time.Local),
				Excerpt:      "从早餐摊、旧书店到傍晚的公交站，社区成员用同一个主题记录城市的不同侧面。",
				Cover:        "cover-a",
				Tags:         []string{"城市观察", "生活记录", "主题共写"},
				Content: []string{
					"这次主题共写没有宏大的题目，只有一个简单的约定：选一条熟悉的街，记录三个让你停下来的瞬间。",
					"有人写早餐摊老板记住了常客的口味，有人写旧书店门口的海报换了三次，还有人写公交站排队时的沉默秩序。",
					"当这些片段被放在一起，城市不再只是背景，而成了社区成员共同参与的一次慢速观察。",
				},
			},
			{
				ID:           "community-life-remote-work",
				CategorySlug: "life",
				Title:        "远程工作者的一天：边界、节奏和自我管理",
				Author:       "林若安",
				PublishedAt:  time.Date(2026, 5, 5, 16, 45, 0, 0, time.Local),
				Excerpt:      "几位远程工作者分享了自己的时间安排，也坦诚记录了效率背后的孤独感。",
				Cover:        "cover-a",
				Tags:         []string{"远程工作", "时间管理", "职业生活"},
				Content: []string{
					"远程工作最容易被误解的一点，是它看起来拥有完整的自由，却也要求更清晰的边界。",
					"几位社区成员把自己的日程拆开：上午处理深度工作，下午留给会议，傍晚固定出门散步，让身体知道一天已经结束。",
					"这些经验不是标准答案，但它们提醒我们，工作方式的变化最终还是要回到人的节奏上。",
				},
			},
			{
				ID:           "community-poem-night-reading",
				CategorySlug: "poem",
				Title:        "夜读会札记：当一首小诗被反复朗读",
				Author:       "许澄",
				PublishedAt:  time.Date(2026, 5, 4, 21, 0, 0, 0, time.Local),
				Excerpt:      "一次线上夜读会让大家发现，文本的节奏往往藏在停顿和呼吸里。",
				Cover:        "cover-c",
				Tags:         []string{"夜读会", "诗词", "文本共读"},
				Content: []string{
					"夜读会开始前，主持人只提出了一个要求：不要急着解释，先把文本读三遍。",
					"第一遍读的是字面意思，第二遍开始听见停顿，第三遍时，大家注意到某些词语会自然变慢。",
					"讨论结束后，有成员把自己的读法整理成笔记，也有人把这一晚的感受改写成了新的短句。",
				},
			},
			{
				ID:           "community-poem-image-practice",
				CategorySlug: "poem",
				Title:        "意象练习：把雨、灯和旧窗写成三个版本",
				Author:       "一枚编辑",
				PublishedAt:  time.Date(2026, 5, 3, 14, 15, 0, 0, time.Local),
				Excerpt:      "社区编辑部发起了一次小练习：同一组意象，分别写成叙事、诗句和评论。",
				Cover:        "cover-c",
				Tags:         []string{"意象练习", "写作训练", "短句"},
				Content: []string{
					"练习的素材很少，只有三个词：雨、灯、旧窗。限制越少，越容易看见每个人真正关心的东西。",
					"有人把它写成下班后的归途，有人写成一段没有寄出的信，也有人从摄影角度讨论光线落在玻璃上的层次。",
					"这类练习适合社区持续进行，因为它不追求标准答案，只鼓励成员把感知写得更具体。",
				},
			},
			{
				ID:           "community-events-may-writing",
				CategorySlug: "events",
				Title:        "五月主题共写开启：记录一个正在变化的地方",
				Author:       "智笔编辑部",
				PublishedAt:  time.Date(2026, 5, 2, 10, 0, 0, 0, time.Local),
				Excerpt:      "本月主题面向所有成员开放，欢迎记录街区、团队、家庭或一个正在调整的项目。",
				Cover:        "cover-a",
				Tags:         []string{"主题共写", "社区活动", "投稿"},
				Content: []string{
					"五月的主题是“正在变化的地方”。它可以是一条街、一间办公室、一个线上社区，也可以是你自己的书桌。",
					"投稿不限制文体，短文、观察笔记、图片说明和技术复盘都可以参与。我们更看重具体细节，而不是宏大的结论。",
					"活动结束后，编辑部会整理一份专题页，把不同成员的视角串联起来，形成一次可回看的社区记录。",
				},
			},
			{
				ID:           "community-about-guidelines",
				CategorySlug: "about",
				Title:        "智笔社区投稿指南：写给第一次发布的你",
				Author:       "智笔编辑部",
				PublishedAt:  time.Date(2026, 5, 1, 11, 30, 0, 0, time.Local),
				Excerpt:      "这份指南说明社区欢迎什么样的内容，以及一篇文章发布前需要检查的几个细节。",
				Cover:        "cover-b",
				Tags:         []string{"社区规则", "投稿指南", "新手上路"},
				Content: []string{
					"智笔欢迎真实、具体、愿意把过程说清楚的内容。你可以写生活经验，也可以写技术复盘，还可以记录一次阅读或创作练习。",
					"发布前建议检查三件事：标题是否明确，摘要是否能说明文章价值，正文是否包含足够具体的场景或方法。",
					"社区不追求统一腔调。我们更希望每位成员都能保留自己的语气，同时让读者知道这篇文章为什么值得被阅读。",
				},
			},
		},
	}
}

func ApplyCommunityContent(ctx context.Context, db *gorm.DB) (Summary, error) {
	if db == nil {
		return Summary{}, fmt.Errorf("db is required")
	}
	if err := database.AutoMigrateContent(db); err != nil {
		return Summary{}, err
	}

	content := CommunityContent()
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		hasLegacyCategoryName := tx.Migrator().HasColumn(&entity.Category{}, "name")
		for _, category := range content.Categories {
			now := time.Now()
			values := categoryColumnValues(category, hasLegacyCategoryName)
			values["created_at"] = now
			values["updated_at"] = now
			updateColumns := []string{"label", "desc", "updated_at"}
			if hasLegacyCategoryName {
				updateColumns = append(updateColumns, "name")
			}

			if err := tx.Table("categories").Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "slug"}},
				DoUpdates: clause.AssignmentColumns(updateColumns),
			}).Create(values).Error; err != nil {
				return err
			}
		}

		for _, post := range content.Posts {
			postRow := entity.Post{
				ID:           post.ID,
				CategorySlug: post.CategorySlug,
				Title:        post.Title,
				Author:       post.Author,
				PublishedAt:  &post.PublishedAt,
				Excerpt:      post.Excerpt,
				Cover:        post.Cover,
				Status:       "published",
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "id"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"category_slug", "title", "author", "published_at", "excerpt", "cover", "status", "updated_at",
				}),
			}).Create(&postRow).Error; err != nil {
				return err
			}

			if err := tx.Where("post_id = ?", post.ID).Delete(&entity.PostTag{}).Error; err != nil {
				return err
			}
			for index, tag := range post.Tags {
				if err := tx.Create(&entity.PostTag{PostID: post.ID, Name: tag, Position: index + 1}).Error; err != nil {
					return err
				}
			}

			if err := tx.Where("post_id = ?", post.ID).Delete(&entity.PostParagraph{}).Error; err != nil {
				return err
			}
			for index, paragraph := range post.Content {
				if err := tx.Create(&entity.PostParagraph{PostID: post.ID, Body: paragraph, Position: index + 1}).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return Summary{}, err
	}

	return Summary{Categories: len(content.Categories), Posts: len(content.Posts)}, nil
}

func categoryColumnValues(category Category, includeLegacyName bool) map[string]interface{} {
	values := map[string]interface{}{
		"slug":  category.Slug,
		"label": category.Label,
		"desc":  category.Desc,
	}
	if includeLegacyName {
		values["name"] = category.Label
	}
	return values
}
