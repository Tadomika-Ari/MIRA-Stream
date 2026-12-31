package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"server/server"
	"strconv"
	"strings"

	api "server/server/api"
	downloader "server/server/core/downloader"
	sessionshare "server/server/core/sessionshare"
	sql "server/server/core/sql"
	cmd "server/server/terminal_cmd"
)

func main() {
	fmt.Println("Démarage du serveur...")
	cfg := server.ServerStart()
	cfg.SessionShare.Ctx, cfg.SessionShare.CancelFunction = context.WithCancel(context.Background())
	fmt.Println("Terminal du serveur :")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("$MIRA-Stream> ")
		if !scanner.Scan() {
			break
		}
		args := strings.Fields(scanner.Text())
		if len(args) == 0 {
			continue
		}
		rep := args[0]
		argument := ""
		if len(args) > 1 {
			argument = args[1]
		}
		// command section
		if rep == "exit" {
			cfg.SessionShare.CancelFunction()
			break
		}
		if rep == "help" {
			cmd.Help()
			continue
		}
		if rep == "vfolder" {
			cmd.ChangeVFolder(&cfg)
			fmt.Printf("After change : %+v\n", cfg)
			continue
		}
		if rep == "list" {
			cmd.TakeFolder(&cfg)
			continue
		}
		if rep == "config" {
			cmd.ViewConfig(cfg)
			continue
		}
		if rep == "start" && cfg.StartStatut == 0 {
			cfg.StartStatut = 1
			go api.SimpleHost(&cfg)
			continue
		}
		if rep == "catalogue" {
			//if err := downloader.GetEpisodeLink("https://anime-sama.tv/catalogue/evangelion/saison1/vostfr/"); err != nil {
			//	fmt.Printf("Episode request failed: %v\n", err)
			//}
			if argument == "" {
				fmt.Println("No argument")
			}
			if len(args) == 2 {
				downloader.GetCatalogue(argument, -1)
				continue
			}
			nb, err := strconv.Atoi(args[2])
			if err != nil {
				fmt.Println("season nb error")
				continue
			}
			downloader.GetCatalogue(argument, nb)
			continue
		}
		if rep == "download" {
			if argument == "" || args[2] == "" {
				fmt.Println("No argument")
				continue
			}
			nb, err := strconv.Atoi(args[2])
			if err != nil {
				fmt.Println("season nb error")
				continue
			}
			if err := downloader.RequestDownloadSeason(argument, nb, cfg); err != nil {
				fmt.Println(err)
			}
			continue
		}
		if rep == "test3" {
			boolean, err := downloader.PingPage("https://anime-sama.tv/catalogue/evangelion/saison1/vostfr/")
			if err != nil {
				fmt.Println("not found", boolean)
			}
			continue
		}
		if rep == "anime_user" {
			if argument == "" {
				fmt.Println("No argument")
				continue
			}
			if err := sql.GetAnimeUserInfo(argument); err != nil {
				fmt.Println("ERROR : ", err)
			}
			continue
		}
		if rep == "all_users" {
			sql.GetAllUsersSQL()
			continue
		}
		if rep == "all_rooms" {
			sessionshare.AllRoom(cfg)
			continue
		}
		if rep == "status" {
			if cfg.StartStatut == 1 {
				println("Server online")
			}
			if cfg.StartStatut == 0 {
				fmt.Println("Server offline")
			}
			continue
		}
		if rep == "cd" {
			if argument == "" {
				fmt.Println("No argument")
				continue
			}
			if err := os.Chdir(argument); err != nil {
				fmt.Printf("error cd: %v\n", err)
				continue
			}
			cfg.Path, _ = os.Getwd()
			fmt.Printf("DEBUG CD : %v\n", cfg.Path)
			continue
		}
		if rep == "ls" {
			folder, _ := os.ReadDir(cfg.Path)
			fmt.Printf("DEBUG LS : %+v\n", folder)
			continue
		}
		fmt.Println("Command not found.")
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error input: %v\n", err)
	}
}
