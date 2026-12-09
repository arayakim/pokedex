package main

func main() {
	url := "https://pokeapi.co/api/v2/location-area/"

	cfg := config{
		next: &url,
	}

	startRepl(&cfg)
}
