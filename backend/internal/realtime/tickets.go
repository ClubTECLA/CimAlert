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

const intervaloLimpieza = 30 * time.Second

type ticketInfo struct {
	userID        uuid.UUID
	sesionVersion int // la del dueño al pedirlo
	expiraEn      time.Time
}

type TicketManager struct {
	mu             sync.Mutex
	tickets        map[string]ticketInfo
	ttl            time.Duration
	ultimaLimpieza time.Time
}

func NewTicketManager() *TicketManager {
	return &TicketManager{
		tickets: make(map[string]ticketInfo),
		ttl:     60 * time.Second,
	}
}

// Crear emite un ticket de un solo uso. sesionVersion permite rechazarlo si
// entre tanto suspendieron la cuenta, aunque ya esté reactivada.
func (m *TicketManager) Crear(userID uuid.UUID, sesionVersion int) (string, error) {
	bytes := make([]byte, 32)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	ticket := hex.EncodeToString(bytes)
	ahora := time.Now()

	m.mu.Lock()
	defer m.mu.Unlock()

	// Limpiar tickets expirados únicamente cada cierto intervalo.
	if m.ultimaLimpieza.IsZero() ||
		ahora.Sub(m.ultimaLimpieza) >= intervaloLimpieza {

		for existente, info := range m.tickets {
			if ahora.After(info.expiraEn) {
				delete(m.tickets, existente)
			}
		}

		m.ultimaLimpieza = ahora
	}

	m.tickets[ticket] = ticketInfo{
		userID:        userID,
		sesionVersion: sesionVersion,
		expiraEn:      ahora.Add(m.ttl),
	}

	return ticket, nil
}

func (m *TicketManager) Consumir(ticket string) (uuid.UUID, int, error) {
	if ticket == "" {
		return uuid.Nil, 0, ErrTicketInvalido
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	info, existe := m.tickets[ticket]
	if !existe {
		return uuid.Nil, 0, ErrTicketInvalido
	}

	delete(m.tickets, ticket)

	// La expiración siempre se comprueba, aunque la limpieza
	// periódica todavía no haya eliminado este ticket.
	if time.Now().After(info.expiraEn) {
		return uuid.Nil, 0, ErrTicketInvalido
	}

	return info.userID, info.sesionVersion, nil
}
