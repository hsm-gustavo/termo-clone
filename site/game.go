package site

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/hsm-gustavo/termo-clone/internal/termo"
	"github.com/hsm-gustavo/termo-clone/site/views"
)

const attempts = 5

func Game(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	date := now.Format(time.DateOnly)
	answer := termo.DailyWord(now)
	guesses := readGuesses(r, date)
	partial := r.Header.Get("HX-Request") == "true"
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "HX-Request")
	board := views.Board{Date: now.Format("02/01/2006")}
	for _, guess := range guesses {
		board.Won = board.Won || termo.Normalize(guess) == termo.Normalize(answer)
	}

	if r.Method == http.MethodPost && !board.Won && len(guesses) < attempts {
		guess := strings.TrimSpace(r.FormValue("guess"))
		switch {
		case r.FormValue("date") != date:
			if partial {
				w.Header().Set("HX-Refresh", "true")
				return
			}
			board.Message = "Começou um novo desafio. Digite seu palpite de hoje."
		case len([]rune(guess)) != 5:
			board.Message = "Digite cinco letras para enviar o palpite."
		case !termo.ValidGuess(guess):
			board.Message = "Essa palavra não está no dicionário. Tente outra."
		default:
			board.Won = termo.Normalize(guess) == termo.Normalize(answer)
			if board.Won {
				guess = answer
			}
			guesses = append(guesses, strings.ToUpper(guess))
			data, _ := json.Marshal(guesses)
			http.SetCookie(w, &http.Cookie{
				Name: "letrica", Value: date + "." + base64.RawURLEncoding.EncodeToString(data),
				Path: "/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode,
				Expires: now.Truncate(24 * time.Hour).Add(24 * time.Hour),
			})
			if !partial {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		}
	}

	board.Used = len(guesses)
	board.Done = board.Won || board.Used == attempts
	if board.Won {
		board.Message = "Você encontrou a palavra!"
	} else if board.Done {
		board.Message = "A palavra era " + strings.ToUpper(answer) + "."
	}
	board.Day = date
	board.Keys = make(map[rune]views.Mark)
	for i, guess := range guesses {
		board.Rows[i] = score(guess, answer)
		for _, tile := range board.Rows[i] {
			key := []rune(termo.Normalize(tile.Letter))[0]
			board.Keys[key] = max(board.Keys[key], tile.Mark)
		}
	}

	component := views.Index(board)
	if partial {
		component = views.Game(board)
	}
	templ.Handler(component).ServeHTTP(w, r)
}

func readGuesses(r *http.Request, day string) []string {
	cookie, err := r.Cookie("letrica")
	if err != nil {
		return nil
	}
	date, value, _ := strings.Cut(cookie.Value, ".")
	if date != day || len(value) > 256 {
		return nil
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil
	}
	var guesses []string
	if json.Unmarshal(data, &guesses) != nil || len(guesses) > attempts {
		return nil
	}
	for _, guess := range guesses {
		if len([]rune(guess)) != 5 || !termo.ValidGuess(guess) {
			return nil
		}
	}
	return guesses
}

func score(guess, answer string) [5]views.Tile {
	var tiles [5]views.Tile
	letters := []rune(termo.Normalize(guess))
	target := []rune(termo.Normalize(answer))
	remaining := make(map[rune]int)
	for i, letter := range []rune(guess) {
		tiles[i] = views.Tile{Letter: strings.ToUpper(string(letter)), Mark: views.Absent}
		if letters[i] == target[i] {
			tiles[i].Mark = views.Exact
		} else {
			remaining[target[i]]++
		}
	}
	for i, letter := range letters {
		if tiles[i].Mark != views.Exact && remaining[letter] > 0 {
			tiles[i].Mark = views.Present
			remaining[letter]--
		}
	}
	return tiles
}
