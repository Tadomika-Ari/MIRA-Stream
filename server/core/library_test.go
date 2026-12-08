package core

import (
    "os"
    "path/filepath"
    "testing"
)

func TestCheckFolderCountsEpisodes(t *testing.T) {
    root := t.TempDir()
    season := filepath.Join(root, "Show", "Season 1")

    if err := os.MkdirAll(season, 0755); err != nil {
        t.Fatal(err)
    }

    for _, name := range []string{"01.mp4", "02.mkv", "notes.txt"} {
        if err := os.WriteFile(filepath.Join(season, name), nil, 0600); err != nil {
            t.Fatal(err)
        }
    }

    var cfg Conf
    cfg.Folder.VideoF = root

    got := Check_Folder(cfg, "Show")
    if got.TotalSeason != 1 {
        t.Errorf("TotalSeason = %d, attendu 1", got.TotalSeason)
    }
    if got.NbEpisode != 2 {
        t.Errorf("NbEpisode = %d, attendu 2", got.NbEpisode)
    }
}

func TestNbFolder(t *testing.T) {
    root := t.TempDir()

    for _, name := range []string{"SNK", "Wistoria"} {
        if err := os.Mkdir(filepath.Join(root, name), 0755); err != nil {
            t.Fatal(err)
        }
    }

    var cfg Conf
    cfg.Folder.VideoF = root

    if got := get_nb_folder(cfg); got != 2 {
        t.Errorf("get_nb_folder() = %d, attendu 2", got)
    }
}

func TestCreateBiblio(t *testing.T) {
    root := t.TempDir()
    var cfg Conf
    cfg.Folder.VideoF = root

    for _, name := range []string{"SNK", "Wistoria"} {
        if err := os.Mkdir(filepath.Join(root, name), 0755); err != nil {
            t.Fatal(err)
        }
    }

    season := filepath.Join(root, "Show", "Season 1")

    if err := os.MkdirAll(season, 0755); err != nil {
        t.Fatal(err)
    }
    for _, name := range []string{"01.mp4", "02.mkv", "notes.txt"} {
        if err := os.WriteFile(filepath.Join(season, name), nil, 0600); err != nil {
            t.Fatal(err)
        }
    }

    if got := CreateBiblio(cfg); got == nil {
        t.Errorf("CreateBiblio nil")
    }
}