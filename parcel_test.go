package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

// getTestParcel
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete
func TestAddGetDelete(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("failed to add parcel: %v", err)
	}
	if id == 0 {
		t.Fatalf("expected non-zero parcel ID")
	}

	// get
	got, err := store.Get(id)
	if err != nil {
		t.Fatalf("failed to get parcel: %v", err)
	}
	if got.Number != id || got.Client != parcel.Client || got.Status != parcel.Status ||
		got.Address != parcel.Address || got.CreatedAt != parcel.CreatedAt {
		t.Fatalf("got parcel does not match added parcel")
	}

	// delete
	err = store.Delete(id)
	if err != nil {
		t.Fatalf("failed to delete parcel: %v", err)
	}
	_, err = store.Get(id)
	if err == nil {
		t.Fatalf("expected error when getting deleted parcel, got none")
	}

}

// TestSetAddress
func TestSetAddress(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("failed to coonect to db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("failed to add parcel: %v", err)
	}

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	if err != nil {
		t.Fatalf("failed to set address: %v", err)
	}

	// check
	got, err := store.Get(id)
	if err != nil {
		t.Fatalf("failed to get parcel: %v", err)
	}
	if got.Address != newAddress {
		t.Fatalf("expected address %s, got %s", newAddress, got.Address)
	}
}

// TestSetStatus
func TestSetStatus(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("failed to add parcel: %v", err)
	}

	// set status
	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	if err != nil {
		t.Fatalf("failed to set status: %v", err)
	}

	// check
	got, err := store.Get(id)
	if err != nil {
		t.Fatalf("failed to get parcel: %v", err)
	}
	if got.Status != newStatus {
		t.Fatalf("expected status %s, got %s", newStatus, got.Status)
	}
}

// TestGetByClient
func TestGetByClient(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		storedParcel, exists := parcelMap[parcel.Number]
		require.True(t, exists, "parcel with number %d not found in parcelMap", parcel.Number)
		require.Equal(t, storedParcel.Client, parcel.Client)
		require.Equal(t, storedParcel.Status, parcel.Status)
		require.Equal(t, storedParcel.Address, parcel.Address)
	}
}
