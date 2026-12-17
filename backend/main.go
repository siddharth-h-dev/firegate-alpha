// Copyright (C) 2026 Siddharth H
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// Main file for Firegate Backend API
// Interact with the Firegate system through API calls
// Acts as the backend for web interface.

package main
import (
	
	// Internal Modules (Coded by me)
	
	"firegate/internal/git"
	"firegate/internal/services"
	"firegate/internal/auth"
	"firegate/internal/metrics"
	
	// External Modules
	
	"log"
	"net/http"
	"encoding/json"
	"fmt"	
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/alexedwards/scs/v2"
	"time"
)

type ApplyRequest struct {
	Message string `json:"message"`
}

var sm *scs.SessionManager

func main() {
	
	sm = scs.New()
	sm.Lifetime = 24 * time.Hour
	
	r := chi.NewRouter()
	r.Use(corsMiddleware)
	r.Use(sm.LoadAndSave)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Login

	r.Post("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON Body", 400)
			return
		}
		
		if err := auth.Verify(req.Username, req.Password); err != nil {
			http.Error(w, "Unauthorized", 401)
			return
		}
		sm.Put(r.Context(), "authenticated", true)
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	})

	// Check for Authentication
	
	r.Get("/api/auth/session", func(w http.ResponseWriter, r *http.Request) {
		isAuthenticated := sm.GetBool(r.Context(), "authenticated")

		w.Header().Set("Content-Type", "application/json")
		if isAuthenticated {
			json.NewEncoder(w).Encode(map[string]bool{"authenticated": true})
			return
		}
		
		json.NewEncoder(w).Encode(map[string]bool{"authenticated": false})
		

	})

	// Group of actions guarded by the auth middleware	
	r.Group(func(r chi.Router) {
		
		r.Use(authMiddleware)
		
		// Get Git repo Tree status
		
		r.Get("/api/git/{repo}/status", func(w http.ResponseWriter, r *http.Request) {
			repo := chi.URLParam(r, "repo")
			status, err := git.GetStatus(repo)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			if status == "" {
				status = "working tree clean"
			}
			json.NewEncoder(w).Encode(map[string]string{"status": status})
		})
		
		// Commit Changes to Git
		
		r.Post("/api/git/{repo}/commit", func(w http.ResponseWriter, r *http.Request) {
			repo := chi.URLParam(r, "repo")
			
			var req ApplyRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err !=nil {
				http.Error(w, "Invalid JSON Body", 400)
				return
			}
			
			if req.Message == "" {
				req.Message = fmt.Sprintf("No Message - Commited via API")
			}
			
			if err := git.CommitChanges(repo, req.Message); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"message": "commited succesfully to " + repo})
			
		})

		// Restart a Service
		
		r.Get("/api/service/{service}/restart", func(w http.ResponseWriter, r *http.Request) {
			svc := chi.URLParam(r, "service")
			
			var serviceType services.ServiceType
			switch svc {
				case  "nftables": serviceType = services.ServiceNftables
				case  "unbound": serviceType = services.ServiceUnbound
				case  "suricata": serviceType = services.ServiceSuricata
				case  "tor": serviceType = services.ServiceTor
				case "motd": serviceType = services.ServiceMOTD
				default:
					http.Error(w, "Unknown Service", 400)
					return
			}
			
			if  err := services.Restart(serviceType); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"message": svc + " restarted with no errors"})
		})
				
		// Apply changes
		
		r.Get("/api/service/{service}/apply", func(w http.ResponseWriter, r *http.Request) {
			svc := chi.URLParam(r, "service")
			
			
			var serviceType services.ServiceType
			switch svc {
				case  "nftables": serviceType = services.ServiceNftables
				case  "unbound": serviceType = services.ServiceUnbound
				case  "suricata": serviceType = services.ServiceSuricata
				case  "tor": serviceType = services.ServiceTor
				case "motd": serviceType = services.ServiceMOTD
				default:
					http.Error(w, "Unknown Service", 400)
					return
			}
			
			if  err := services.ApplyConfig(serviceType); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"message": svc + " config applied "})
		})
		
		// Get Dashboard Stats
		
		r.Get("/api/metrics/dashboard", func(w http.ResponseWriter, r *http.Request) {
			stats, err := metrics.DashboardBundle()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type","application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(stats))
		})
		
	
	})
	
	log.Println("Firegate Backend Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// Middleware

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
		// Check for Authentication
		isAuthenticated := sm.GetBool(r.Context(), "authenticated")
		
		if !isAuthenticated {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "Access Denied. Authentication required."})
			return
		}
		
		next.ServeHTTP(w, r)		
	})	
}

// Cross-Origin Resource Sharing (CORS) Handler

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}
