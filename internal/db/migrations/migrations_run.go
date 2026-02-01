package migrations

import (
	"database/sql"
	"log"
)

// RunMigrations runs ordered migration functions and logs fatal on error.
func RunMigrations(database *sql.DB) {
	dbConn = database
	steps := []struct {
		name string
		fn   func() error
	}{
		{"users", createUsersTable},
		{"sessions", createSessionsTable},
		{"categories", createCategoriesTable},
		{"posts", createPostsTable},
		{"comments", createCommentsTable},
		{"post_reactions", createPostReactionsTable},
		{"comment_reactions", createCommentReactionsTable},
		{"post_categories", createPostCategoriesTable},
		{"chats", createChatsTable},
		{"chat_participants", createChatParticipantsTable},
		{"chat_messages", createChatMessagesTable},
		{"chat_indexes", createChatMessagesIndexes},
		{"chat_triggers", createChatTriggers},
	}
	for _, step := range steps {
		if err := step.fn(); err != nil {
			log.Fatalf("Error creating %s: %v", step.name, err)
		}
	}
}

