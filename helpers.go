package main

import (
	"strings"
)

func FindSlugAndId(auxsrc *AuxSrcESportsClass, livesource []LiveSourceSrchClass, slug *string, id *int) {
	for i := range auxsrc.Games {
		t1 := auxsrc.Games[i].Bet_Updates.Team_1.Name
		t2 := auxsrc.Games[i].Bet_Updates.Team_2.Name
		t1 = strings.ToLower(t1)
		t2 = strings.ToLower(t2)
		if t1 == resolvedTeamA && t2 == resolvedTeamB || t2 == resolvedTeamA && t1 == resolvedTeamB {
			*slug = auxsrc.Games[i].Slug
		} else if t1 == resolvedTeamA || t2 == resolvedTeamA || t1 == resolvedTeamB || t2 == resolvedTeamB {
			auxsrc.Games[i].Priority = 1
		}
	}
	for i := range livesource {
		t1 := livesource[i].Team1
		t2 := livesource[i].Team2
		t1 = strings.ToLower(t1)
		t2 = strings.ToLower(t2)
		if t1 == resolvedTeamA && t2 == resolvedTeamB || t2 == resolvedTeamA && t1 == resolvedTeamB {
			*id = livesource[i].Id
		} else if t1 == resolvedTeamA || t2 == resolvedTeamA || t1 == resolvedTeamB || t2 == resolvedTeamB {
			livesource[i].Priority = 1
		}
	}

	// Fallback to priority-based fuzzy matching if no exact two-team match is found
	if *slug == "" {
		bestScore := 0
		for i := range auxsrc.Games {
			if auxsrc.Games[i].Priority > 0 {
				t1 := strings.ToLower(auxsrc.Games[i].Bet_Updates.Team_1.Name)
				t2 := strings.ToLower(auxsrc.Games[i].Bet_Updates.Team_2.Name)

				target, query := t2, resolvedTeamB
				if t2 == resolvedTeamB {
					target, query = t1, resolvedTeamA
				} else if t1 == resolvedTeamB {
					target, query = t2, resolvedTeamA
				} else if t2 == resolvedTeamA {
					target, query = t1, resolvedTeamB
				} else if t1 == resolvedTeamA {
					target, query = t2, resolvedTeamB
				}

				score := 0
				for _, r := range query {
					if strings.ContainsRune(target, r) {
						score++
					}
				}

				if score >= bestScore {
					bestScore = score
					*slug = auxsrc.Games[i].Slug
				}
			}
		}
	}
	if *id == 0 {
		bestScore := 0
		for i := range livesource {
			if livesource[i].Priority > 0 {
				t1 := strings.ToLower(livesource[i].Team1)
				t2 := strings.ToLower(livesource[i].Team2)

				target, query := t2, resolvedTeamB
				if t2 == resolvedTeamB {
					target, query = t1, resolvedTeamA
				} else if t1 == resolvedTeamB {
					target, query = t2, resolvedTeamA
				} else if t2 == resolvedTeamA {
					target, query = t1, resolvedTeamB
				} else if t1 == resolvedTeamA {
					target, query = t2, resolvedTeamB
				}

				score := 0
				for _, r := range query {
					if strings.ContainsRune(target, r) {
						score++
					}
				}

				if score >= bestScore {
					bestScore = score
					*id = livesource[i].Id
				}
			}
		}
	}
}
