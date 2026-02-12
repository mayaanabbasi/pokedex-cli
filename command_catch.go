package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	chance := rand.Intn(pokemon.BaseExperience)
	canCatch := pokemon.BaseExperience-chance < 40
	if canCatch {
		fmt.Println(pokemon.Name, "was caught!")
		cfg.caughtPokemon[pokemon.Name] = pokemon
		return nil
	}

	fmt.Println(pokemon.Name, "escaped!")
	return nil
}
