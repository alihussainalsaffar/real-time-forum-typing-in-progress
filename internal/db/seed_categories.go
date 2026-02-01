package db


// SeedCategories inserts default categories if they do not exist.
func SeedCategories() {
	categories := []string{
		"Announcements", "Events", "Feedback & Suggestions", "General Discussion",
		"Guides & Tutorials", "Hardware", "Help & Support", "News & Updates",
		"Off-Topic", "Other", "Programming", "Sports",
	}
	for _, cat := range categories {
		_, err := DB.Exec("INSERT OR IGNORE INTO categories (id, name) VALUES (lower(hex(randomblob(16))), ?)", cat)
		if err != nil {
		}
	}
}



