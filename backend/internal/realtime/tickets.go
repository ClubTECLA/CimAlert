package realtime

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrTicketInvalido = errors.New("ticket inválido o expirado")

type ticketInfo struct {
	userID   uuid.UUID
	expiraEn time.Time
}

type TicketManager struct {
	mu      sync.Mutex
	tickets map[string]ticketInfo
	ttl     time.Duration
}

func NewTicketManager() *TicketManager {
	return &TicketManager{
		tickets: make(map[string]ticketInfo),
		ttl:     60 * time.Second,
	}
}

func (m *TicketManager) Crear(userID uuid.UUID) (string, error) {
	bytes := make([]byte, 32)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	ticket := hex.EncodeToString(bytes)
	ahora := time.Now()

	m.mu.Lock()
	defer m.mu.Unlock()

	// Limpiar tickets expirados.
	for existente, info := range m.tickets {
		if ahora.After(info.expiraEn) {
			delete(m.tickets, existente)
		}
	}

	m.tickets[ticket] = ticketInfo{
		userID:   userID,
		expiraEn: ahora.Add(m.ttl),
	}

	return ticket, nil
}

func (m *TicketManager) Consumir(ticket string) (uuid.UUID, error) {
	if ticket == "" {
		return uuid.Nil, ErrTicketInvalido
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	info, existe := m.tickets[ticket]
	if !existe {
		return uuid.Nil, ErrTicketInvalido
	}

	delete(m.tickets, ticket)

	if time.Now().After(info.expiraEn) {
		return uuid.Nil, ErrTicketInvalido
	}

	return info.userID, nil
}
