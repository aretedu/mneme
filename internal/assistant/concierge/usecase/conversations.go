package usecase

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/kit/audit"
)

const (
	MaxConversations = 100
	conversationPage = 100
)

func (s *Service) startConversation(ctx context.Context, userID uuid.UUID) (domain.Conversation, error) {
	now := s.now()

	c, err := s.repo.EmptyConversation(ctx, userID)
	if err == nil {
		c.UpdatedAt = now
		if err := s.repo.UpdateConversation(ctx, c); err != nil {
			return domain.Conversation{}, err
		}

		return c, nil
	}

	if !errors.Is(err, domain.ErrNotFound) {
		return domain.Conversation{}, err
	}

	n, err := s.repo.CountConversations(ctx, userID)
	if err != nil {
		return domain.Conversation{}, err
	}

	if n >= MaxConversations {
		return domain.Conversation{}, &domain.ValidationError{
			Message: fmt.Sprintf("you have %d conversations; delete an old one first", MaxConversations),
		}
	}

	c = domain.Conversation{ID: s.newID(), UserID: userID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.InsertConversation(ctx, c); err != nil {
		return domain.Conversation{}, err
	}

	return c, nil
}

func (s *Service) title(ctx context.Context, conv *domain.Conversation, text string) error {
	if conv.Title != "" {
		return nil
	}

	title := domain.TitleFrom(text)
	if err := s.repo.TitleConversation(ctx, conv.UserID, conv.ID, title); err != nil {
		return err
	}

	conv.Title = title

	return nil
}

func (s *Service) Conversations(ctx context.Context, userID uuid.UUID) ([]domain.ConversationSummary, error) {
	return s.repo.UserConversations(ctx, userID, conversationPage)
}

func (s *Service) CreateConversation(ctx context.Context, userID uuid.UUID) (domain.Conversation, error) {
	return s.startConversation(ctx, userID)
}

func (s *Service) RenameConversation(
	ctx context.Context, userID, id uuid.UUID, title string,
) (domain.Conversation, error) {
	clean, err := domain.CleanTitle(title)
	if err != nil {
		return domain.Conversation{}, err
	}

	if err := s.repo.RenameConversation(ctx, userID, id, clean); err != nil {
		return domain.Conversation{}, err
	}

	return s.repo.GetConversation(ctx, userID, id)
}

func (s *Service) DeleteConversation(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.repo.DeleteConversation(ctx, userID, id); err != nil {
		return err
	}

	s.audit.Record(ctx, userID, "chat_conversation_deleted", audit.Subject{Type: "conversation", ID: id.String()}, nil)

	return nil
}

func (s *Service) Messages(ctx context.Context, userID, id uuid.UUID) ([]domain.Message, error) {
	if _, err := s.repo.GetConversation(ctx, userID, id); err != nil {
		return nil, err
	}

	return s.repo.RecentMessages(ctx, id, conversationPage)
}
