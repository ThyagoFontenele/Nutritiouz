package chat

import (
	"testing"
	"time"
)

func received(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	case <-time.After(50 * time.Millisecond):
		return false
	}
}

func TestPublishReachesOnlyTheSamePair(t *testing.T) {
	hub := NewHub()
	pair := PairKey{NutritionistID: 1, PatientID: 2}
	other := PairKey{NutritionistID: 1, PatientID: 3}

	first, unsubscribeFirst := hub.Subscribe(pair)
	defer unsubscribeFirst()
	second, unsubscribeSecond := hub.Subscribe(pair)
	defer unsubscribeSecond()
	stranger, unsubscribeStranger := hub.Subscribe(other)
	defer unsubscribeStranger()

	hub.Publish(pair)

	if !received(first) || !received(second) {
		t.Fatal("as duas conexões do par deviam receber o aviso")
	}
	if received(stranger) {
		t.Fatal("outro par não pode receber o aviso")
	}
}

func TestUnsubscribeRemovesConnectionAndEmptyPair(t *testing.T) {
	hub := NewHub()
	pair := PairKey{NutritionistID: 1, PatientID: 2}

	events, unsubscribe := hub.Subscribe(pair)
	if got := hub.Count(pair); got != 1 {
		t.Fatalf("Count = %d, want 1", got)
	}

	unsubscribe()
	unsubscribe() // idempotente

	if got := hub.Count(pair); got != 0 {
		t.Fatalf("Count = %d depois do unsubscribe, want 0", got)
	}
	if _, exists := hub.subs[pair]; exists {
		t.Fatal("par sem conexões devia sair do mapa")
	}

	hub.Publish(pair)
	if received(events) {
		t.Fatal("conexão encerrada não pode receber aviso")
	}
}

func TestPublishNeverBlocksAndCoalesces(t *testing.T) {
	hub := NewHub()
	pair := PairKey{NutritionistID: 1, PatientID: 2}

	events, unsubscribe := hub.Subscribe(pair)
	defer unsubscribe()

	done := make(chan struct{})
	go func() {
		for range 20 {
			hub.Publish(pair)
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish bloqueou com um assinante que não lê")
	}

	if !received(events) {
		t.Fatal("devia haver um aviso pendente")
	}
	if received(events) {
		t.Fatal("avisos seguidos deviam se fundir num só")
	}
}
