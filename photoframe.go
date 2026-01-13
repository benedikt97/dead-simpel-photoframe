package main

import (
    "encoding/json"
    "log"
    "math/rand"
    "html/template"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "time"
)

type Config struct {
    PhotoDirs      []string
    TransitionTime int
    Port           string
}

var (
    config     Config
    photoFiles []string
    tmpl       *template.Template
)

func main() {
    rand.Seed(time.Now().UnixNano())
    
    loadConfigFromEnv()
    loadPhotos()
    loadTemplates()

    http.HandleFunc("/", serveIndex)
    http.HandleFunc("/api/random-photo", serveRandomPhoto)
    http.HandleFunc("/api/config", serveConfig)
    http.HandleFunc("/photos/", serveSecurePhoto)

    log.Printf("Starting server on port %s", config.Port)
    log.Printf("Loaded %d photos", len(photoFiles))
    log.Printf("Photo directories: %v", config.PhotoDirs)
    log.Printf("Transition time: %d seconds", config.TransitionTime)
    
    log.Fatal(http.ListenAndServe(":"+config.Port, nil))
}

func loadConfigFromEnv() {
    // HTTP Port
    config.Port = getEnv("PORT", "8080")
    
    // Transition Time 
    transitionStr := getEnv("TRANSITION_TIME", "10")
    transition, err := strconv.Atoi(transitionStr)
    if err != nil {
        log.Printf("Invalid TRANSITION_TIME, using default 10")
        transition = 10
    }
    config.TransitionTime = transition
    
    // Photo Directories (csv)
    photoDirsStr := getEnv("PHOTO_DIRS", "/photos")
    config.PhotoDirs = strings.Split(photoDirsStr, ",")
    for i := range config.PhotoDirs {
        config.PhotoDirs[i] = strings.TrimSpace(config.PhotoDirs[i])
    }
    filtered := []string{}
    for _, dir := range config.PhotoDirs {
        if dir != "" {
            filtered = append(filtered, dir)
        }
    }
    config.PhotoDirs = filtered
    
    if len(config.PhotoDirs) == 0 {
        log.Fatal("No photo directories configured! PHOTO_DIRS environment variable is empty.")
    }
}

func getEnv(key, defaultValue string) string {
    value := os.Getenv(key)
    if value == "" {
        return defaultValue
    }
    return value
}

func loadPhotos() {
    photoFiles = []string{}
    validExtensions := map[string]bool{
        ".jpg":  true,
        ".jpeg": true,
        ".png":  true,
        ".gif":  false,
        ".webp": false,
    }

    for _, dir := range config.PhotoDirs {
        log.Printf("Scanning directory: %s", dir)
        
        err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
            if err != nil {
                log.Printf("Error accessing %s: %v", path, err)
                return nil
            }

            if !info.IsDir() {
                ext := strings.ToLower(filepath.Ext(path))
                if validExtensions[ext] {
                    photoFiles = append(photoFiles, path)
                }
            }
            return nil
        })

        if err != nil {
            log.Printf("Error walking directory %s: %v", dir, err)
        }
    }

    if len(photoFiles) == 0 {
        log.Fatal("No photos found in configured directories!")
    }
}

func loadTemplates() {
    var err error
    tmpl, err = template.ParseFiles("templates/index.html")
    if err != nil {
        log.Fatalf("Failed to load templates: %v", err)
    }
    log.Println("Templates loaded")
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    
    err := tmpl.Execute(w, nil)
    if err != nil {
        log.Printf("Template error: %v", err)
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
    }
}

func serveSecurePhoto(w http.ResponseWriter, r *http.Request) {
    requestedPath := strings.TrimPrefix(r.URL.Path, "/photos/")
    requestedPath = strings.ReplaceAll(requestedPath, "%20", " ")
    fullPath := "/" + requestedPath
    allowed := false
    for _, photo := range photoFiles {
        if photo == fullPath {
            allowed = true
            break
        }
    }
    
    if !allowed {
        log.Printf("Blocked access to: %s (not in photoFiles)", fullPath)
        http.Error(w, "Forbidden: File not in allowed list", http.StatusForbidden)
        return
    }
    
    cleanPath := filepath.Clean(fullPath)
    if cleanPath != fullPath {
        log.Printf("Blocked path traversal attempt: %s", r.URL.Path)
        http.Error(w, "Forbidden: Invalid path", http.StatusForbidden)
        return
    }
    
    fileInfo, err := os.Stat(fullPath)
    if err != nil {
        log.Printf("File not found: %s", fullPath)
        http.Error(w, "File not found", http.StatusNotFound)
        return
    }
    
    if fileInfo.IsDir() {
        log.Printf("Blocked directory access: %s", fullPath)
        http.Error(w, "Forbidden: Cannot serve directories", http.StatusForbidden)
        return
    }
    
    log.Printf("Serving: %s", fullPath)
    http.ServeFile(w, r, fullPath)
}

func serveRandomPhoto(w http.ResponseWriter, r *http.Request) {
    if len(photoFiles) == 0 {
        http.Error(w, "No photos available", http.StatusNotFound)
        return
    }

    photoPath := photoFiles[rand.Intn(len(photoFiles))]
    
    response := map[string]string{
        "path": "/photos" + photoPath,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func serveConfig(w http.ResponseWriter, r *http.Request) {
    response := map[string]int{
        "transition_time": config.TransitionTime,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}
