package seed

import "testing"

func TestCommunityContentHasPublishablePosts(t *testing.T) {
	content := CommunityContent()

	if len(content.Categories) < 5 {
		t.Fatalf("expected at least five categories, got %d", len(content.Categories))
	}
	if len(content.Posts) < 8 {
		t.Fatalf("expected at least eight posts, got %d", len(content.Posts))
	}

	categories := make(map[string]bool)
	for _, category := range content.Categories {
		if category.Slug == "" || category.Label == "" || category.Desc == "" {
			t.Fatalf("category must have slug, label and desc: %#v", category)
		}
		if categories[category.Slug] {
			t.Fatalf("duplicate category slug %q", category.Slug)
		}
		categories[category.Slug] = true
	}

	posts := make(map[string]bool)
	for _, post := range content.Posts {
		if post.ID == "" || post.CategorySlug == "" || post.Title == "" || post.Author == "" {
			t.Fatalf("post must have id, category, title and author: %#v", post)
		}
		if posts[post.ID] {
			t.Fatalf("duplicate post id %q", post.ID)
		}
		posts[post.ID] = true
		if !categories[post.CategorySlug] {
			t.Fatalf("post %q references unknown category %q", post.ID, post.CategorySlug)
		}
		if len(post.Tags) == 0 {
			t.Fatalf("post %q should have tags", post.ID)
		}
		if len(post.Content) < 3 {
			t.Fatalf("post %q should have at least three paragraphs", post.ID)
		}
	}
}

func TestCategoryColumnValuesCanIncludeLegacyName(t *testing.T) {
	category := Category{Slug: "tech", Label: "技术专栏", Desc: "工程实践"}

	values := categoryColumnValues(category, true)

	if values["name"] != category.Label {
		t.Fatalf("expected legacy name column to mirror label, got %#v", values["name"])
	}
	if values["slug"] != category.Slug || values["label"] != category.Label || values["desc"] != category.Desc {
		t.Fatalf("unexpected category values: %#v", values)
	}
}

func TestCategoryColumnValuesCanOmitLegacyName(t *testing.T) {
	category := Category{Slug: "tech", Label: "技术专栏", Desc: "工程实践"}

	values := categoryColumnValues(category, false)

	if _, ok := values["name"]; ok {
		t.Fatalf("expected legacy name column to be omitted, got %#v", values)
	}
}
