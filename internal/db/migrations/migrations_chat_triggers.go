package migrations

// createChatTriggers creates triggers for chat message bookkeeping.
func createChatTriggers() error {
	if _, err := dbConn.Exec(`
		CREATE TRIGGER IF NOT EXISTS validate_chat_message_sender
		BEFORE INSERT ON chat_messages
		FOR EACH ROW
		BEGIN
			SELECT CASE
				WHEN (
					SELECT COUNT(*)
					FROM chat_participants
					WHERE chat_id = NEW.chat_id AND user_id = NEW.sender_id
				) = 0
				THEN RAISE(ABORT, 'Sender must be a participant of the chat')
			END;
		END;`); err != nil {
		return err
	}
	_, err := dbConn.Exec(`
		CREATE TRIGGER IF NOT EXISTS limit_chat_participants
		BEFORE INSERT ON chat_participants
		FOR EACH ROW
		BEGIN
			SELECT
				CASE
					WHEN (
						SELECT COUNT(*)
						FROM chat_participants
						WHERE chat_id = NEW.chat_id
					) >= 2
					THEN RAISE(ABORT, 'Chat can only have 2 participants')
				END;
		END;`)
	return err
}
