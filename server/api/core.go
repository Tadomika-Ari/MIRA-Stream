package api

import (
	"fmt"
	"net/http"

	srv "server/server"
)

func SimpleHost(cfg *srv.Conf) {
	var port string
	RequestHealth(*cfg)              // get health server
	RequestFolder(*cfg)              // For take folder
	RequestFile(*cfg)                // take file
	RequestLibrary(*cfg)             // create library
	RequestAnilist(*cfg)             // get info api Anilist
	RequestLogin(*cfg)               // send all user for login
	RequestDeleteUser(cfg)           // delete user
	RequestAddUser(cfg)              // add user
	RequestPPUser(*cfg)              // Take image user
	RequestUser(*cfg)                // Get user info
	RequestUserAnime(*cfg)           // Get personal list for check favorite anime
	RequestAddFavoriteAnime(*cfg)    // Add anime in favorite
	RequestDeleteFavoriteAnime(*cfg) // Remove anime in favorite list
	RequestStartSession(*cfg)        // Create and expose server for SessionShare
	RequestStopSession(*cfg)         // Stop Session Share
	WebSocketRoomControl(cfg)
	RequestDeleteRoom(cfg)
	RequestCreateRoom(cfg)
	RequestRoomStatus(cfg)
	RequestSearch(*cfg)
	RequestDownloadAnime(*cfg)

	fmt.Println("API lancer")
	port = ":" + fmt.Sprintf("%d", cfg.Server.Port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		fmt.Println("error server")
		cfg.StartStatut = 0
	}
}
