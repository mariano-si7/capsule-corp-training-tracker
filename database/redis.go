package database

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"capsule-corp-training/models"
)

const sessionKeyPrefix = "session:"

type memSessionEntry struct {
	User      models.User
	ExpiresAt time.Time
}

// RedisSessionStore gestiona las sesiones de usuario en Redis con respaldo automático en memoria.
type RedisSessionStore struct {
	client        *redis.Client
	useRedis      bool
	mu            sync.RWMutex
	memSessions   map[string]memSessionEntry
	revokedTokens map[string]time.Time
}

// NewMemorySessionStore crea un almacén de sesiones en memoria (útil para pruebas unitarias o fallback).
func NewMemorySessionStore() *RedisSessionStore {
	return &RedisSessionStore{
		useRedis:      false,
		memSessions:   make(map[string]memSessionEntry),
		revokedTokens: make(map[string]time.Time),
	}
}

// InitRedis inicializa la conexión con Redis usando REDIS_URL o el parámetro addr.
// Si Redis no responde, activa el respaldo en memoria para evitar caídas en desarrollo local.
func InitRedis(addr string) *RedisSessionStore {
	if strings.TrimSpace(addr) == "" {
		addr = strings.TrimSpace(os.Getenv("REDIS_URL"))
	}
	if addr == "" {
		addr = "127.0.0.1:6379"
	}

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		DialTimeout:  800 * time.Millisecond,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		log.Printf("[Redis Advertencia] Redis no disponible en %s (%v). Usando almacén en memoria como respaldo.", addr, err)
		return NewMemorySessionStore()
	}

	log.Printf("[Redis] Conectado exitosamente en %s para gestión de sesiones.", addr)
	return &RedisSessionStore{
		client:        client,
		useRedis:      true,
		memSessions:   make(map[string]memSessionEntry),
		revokedTokens: make(map[string]time.Time),
	}
}

// IsRedisActive indica si la conexión activa está respaldada por un servidor Redis real.
func (s *RedisSessionStore) IsRedisActive() bool {
	return s.useRedis && s.client != nil
}

// StoreSession guarda una sesión activa en Redis con su TTL correspondiente.
func (s *RedisSessionStore) StoreSession(ctx context.Context, token string, user *models.User, ttl time.Duration) error {
	if strings.TrimSpace(token) == "" || user == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}

	if s.IsRedisActive() {
		raw, err := json.Marshal(user)
		if err != nil {
			return err
		}
		return s.client.Set(ctx, sessionKeyPrefix+token, raw, ttl).Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.revokedTokens != nil {
		delete(s.revokedTokens, token)
	}
	s.memSessions[token] = memSessionEntry{
		User:      *user,
		ExpiresAt: time.Now().Add(ttl),
	}
	return nil
}

// GetSession recupera el usuario asociado a un token si la sesión sigue activa en Redis.
func (s *RedisSessionStore) GetSession(ctx context.Context, token string) (*models.User, error) {
	if strings.TrimSpace(token) == "" {
		return nil, nil
	}

	if s.IsRedisActive() {
		val, err := s.client.Get(ctx, sessionKeyPrefix+token).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return nil, nil
			}
			return nil, err
		}
		var user models.User
		if err := json.Unmarshal([]byte(val), &user); err != nil {
			return nil, err
		}
		return &user, nil
	}

	s.mu.RLock()
	entry, ok := s.memSessions[token]
	s.mu.RUnlock()
	if !ok {
		return nil, nil
	}
	if time.Now().After(entry.ExpiresAt) {
		s.mu.Lock()
		delete(s.memSessions, token)
		s.mu.Unlock()
		return nil, nil
	}
	u := entry.User
	return &u, nil
}

// DeleteSession elimina una sesión de Redis (revocación inmediata en logout).
func (s *RedisSessionStore) DeleteSession(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}

	if s.IsRedisActive() {
		return s.client.Del(ctx, sessionKeyPrefix+token).Err()
	}

	s.mu.Lock()
	delete(s.memSessions, token)
	if s.revokedTokens == nil {
		s.revokedTokens = make(map[string]time.Time)
	}
	s.revokedTokens[token] = time.Now().Add(7 * 24 * time.Hour)
	s.mu.Unlock()
	return nil
}

// IsRevoked indica si un token fue cerrado explícitamente mediante Logout en modo sin Redis.
func (s *RedisSessionStore) IsRevoked(token string) bool {
	if strings.TrimSpace(token) == "" {
		return false
	}
	s.mu.RLock()
	exp, ok := s.revokedTokens[token]
	s.mu.RUnlock()
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		s.mu.Lock()
		delete(s.revokedTokens, token)
		s.mu.Unlock()
		return false
	}
	return true
}

// Close cierra la conexión con Redis si está activa.
func (s *RedisSessionStore) Close() error {
	if s.client != nil {
		return s.client.Close()
	}
	return nil
}
