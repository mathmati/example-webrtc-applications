// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteLobby(t *testing.T) {
	db := lobbyDatabase{lobbyList: make(map[string]*lobby)}
	id := db.makeLobby()
	done := make(chan struct{})
	deleted := httptest.NewRecorder()
	go func() {
		defer close(done)
		db.lobbyDelete(deleted, httptest.NewRequest(http.MethodGet, "/lobby/delete?id="+id, nil))
	}()
	select {
	case <-done:
		require.Equal(t, http.StatusOK, deleted.Code)
	case <-time.After(2 * time.Second):
		require.FailNow(t, "deleting a lobby did not return")
	}

	for _, tc := range []struct {
		path    string
		handler http.HandlerFunc
	}{
		{"/lobby/join?id=" + id, db.lobbyJoin},
		{"/lobby/unregisteredPlayers?id=" + id, db.lobbyUnregisteredPlayers},
		{"/offer/get?lobby_id=" + id + "&player_id=0", db.offerGet},
		{"/answer/get?lobby_id=" + id + "&player_id=0", db.answerGet},
	} {
		res := httptest.NewRecorder()
		tc.handler(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
		assert.Equal(t, http.StatusNotFound, res.Code, tc.path)
	}

	next := db.makeLobby()
	res := httptest.NewRecorder()
	db.lobbyJoin(res, httptest.NewRequest(http.MethodGet, "/lobby/join?id="+next, nil))
	require.Equal(t, http.StatusOK, res.Code)
	assert.JSONEq(t, `{"ID":1}`, res.Body.String())
}
