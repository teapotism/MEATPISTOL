// Copyright 2017, The Meatpistol Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"
	"math/rand"

	"github.com/sfdcsec/pkg/std"
	"github.com/ttacon/chalk"
)

var (
	numQuotes         int
	authorProbability []float32
)

// Returns randomly selected (author, quote).
func selectQuote() (string, string) {

	// init quote system if required
	if authorProbability == nil {
		authorProbability = make([]float32, len(authors))
		numQuotes = 0

		// calculate number of quotes
		for _, a := range authors {
			numQuotes += len(quotes[a])
		}

		// calculate author's weighted probability
		for i, a := range authors {
			authorProbability[i] = float32(len(quotes[a])) / float32(numQuotes)
		}
	}

	// choose author on weighted probability
	a := authors[0]
	x := rand.Float32()
	n := float32(0)
	for i, author := range authors {
		n += authorProbability[i]
		if x < n {
			a = author
			break
		}
	}

	// choose quote by author
	q := quotes[a][rand.Intn(len(quotes[a]))]
	return a, q
}

// Returns banner quote as a styled string.
func quote() string {

	// populate authors on first run
	if len(authors) == 0 {
		for k, _ := range quotes {
			authors = append(authors, k)
		}
	}

	// select author/quote
	a, q := selectQuote()

	// wrap the quote
	by := chalk.Magenta.Color(a)
	wrapped, space := std.WordWrap(q, 80)

	// add author inline or on next line
	s := ""
	if space >= len(by) {
		s = fmt.Sprintf("\"%s\" - %s\n", wrapped, by)
	} else {
		s = fmt.Sprintf("\"%s\"\n - %s\n", wrapped, by)
	}
	return s
}

// List of all authors
var authors []string

// List of all quotes.
var quotes = map[string][]string{

	"Taylor Swift (@SwiftOnSecurity)": []string{
		"People are software running on hardware, both built for lives we no longer live.",
		"Machines are going to take your job, and then they're going to take your life.",
		"The only thing not digital in cyber war is the blood.",
		"Mouths are how we communicate, so kissing is kind of like rubbing two ethernet ports together.",
		"Something you know. Password. Something you have. RSA token. Something you are. Fingerprint. Something you pretend to be. Happy.",
		"You belong on the internet of things because you're a tool.",
		"Trust does not scale because trust is not reducible to math.",
		"As the bulbs flash, I can't help but think of cyberwar - When the arcing death of electric transformers will light the night, leaving our nation in darkness.",
		"There is no need to penetrate a network when you can breach the people who run it. Networks are hard. People are soft.",
		"The Internet of Things is the nightmare of pervasive embedded insecurity made real.",
		"My honeypots are bear traps.",
		"Next time you get a weird email or if a website tells you to download something, ask yourself: 'What would Taylor Swift do?' Stop thinking you aren't a target. You are. Start acting like it. Start acting like Taylor Swift.",
		"The only children that men will ever birth are the machines that will end humanity.",
		"The death of millions begins with the birth of a machine.",
		"Machines birthed by men will set fire to the children of women.",
		"You can eliminate irreducible complexity - just fire everyone who understands it. Now you have a simple black box.",
		"Cyberwar does not determine who is right, only who is left.",
		"A machine is a vessel humanity uses to abstract and blame its own failures on implied conscious whims of the inanimate.",
		"Mass surveillance is the elegant oppression, a panopticon without bars. Its cage is small but out of sight, behind the eyes - on the mind.",
		"Only the dead have seen the end of cyberwar.",
		"Just because I'm vulnerable doesn't mean I'm exploitable.",
		"An algorithm chooses. A machine relays. An interface commands. A human obeys.",
		"Predicting doom from the technology of tomorrow ignores the nightmare of technology today.",
		"Every promise should come with a TTL because no promise is kept forever.",
		"So many sit idle, thinking their self-assured mastery of computer and network will save them from the ills ahead. I ask you, those in the audience today: What shielding does an intimate understanding of fission provide against the radiance of a nuclear blast?",
		"The supreme art of cyberwar is to subdue the enemy without fighting.",
		"The most vulnerable hardware on any network is the human mind.",
		"I code at night. Beauty sleep is for ugly people.",
		"Talk computer security to me.",
		"Before you can prevent data loss, you must understand why it happens. Sex, money, power, ideology and spite - all reasons employees compromise data. Do you know why machines compromise data? Because someone asked them for it. Now decide which scares you more.",
		"To love is the greatest vulnerability. To be loved, the greatest exploit.",
		"Programming is like any profession where you sit in front of a box and hate yourself for not thinking enough like a machine.",
		"You can't dictate dense InfoSec concepts to people who read BuzzFeed. You need a simple, bulleted list next to very pretty pictures of me, Taylor Swift.",
		"I am Satoshi Nakamoto.",
		"In this simulation, I am not the woman in the red dress. I am the chosen one.",
		"Computer security will never know peace until a machine can look at another and feel fear. For its family. For its country. For itself.",
		"Over 7 billion humans, living closer and denser than ever in history, many on a worldwide instant communication platform. And you're alone.",
		"Why the NSA always be hatin'?",
		"What's the difference between viruses, trojan, worms, etc.? It doesn't matter, It's all crap no one wants on their computer. Stop teaching users worthless information they'll never use.",
	},

	"Cereal Killer": []string{
		"Spandex: it’s a privilege, not a right.",
		"When I was a child, I spoke as a child, I understood as a child, I thought as a child, but when I became a man, I put away childish things. What? It's Corinthians one, chapter thirteen verse eleven.",
		"FYI man, alright. You could sit at home, and do like absolutely nothing, and your name goes through like 17 computers a day. 1984? Yeah right, man. That's a typo. Orwell is here now. He's livin' large. We have no names, man. No names. We are nameless!",
		" I kinda feel like God.",
	},

	"Zero Cool": []string{
		"Mess with the best, die like the rest.",
		"Hack the planet! Hack the planet!",
	},

	"Acid Burn": []string{
		"I hope you don't screw like you type.",
		"Never send a boy to do a woman's job.",
		"You wish! You'll do shitwork, scan, crack copyrights...",
	},

	"Razor": []string{
		"Remember, hacking is more than just a crime. It's a survival trait.",
	},

	"The Phantom Freak": []string{
		"It's in that place where I put that thing that time.",
	},

	"The Plague": []string{
		"There is no right and wrong. There's only fun and boring.",
		"Never fear, I is here.",
		"Kid, don't threaten me. There are worse things than death, and uh, I can do all of them.",
		"Someone didn't bother reading my carefully prepared memo on commonly-used passwords. Now, then, as I so meticulously pointed out, the four most-used passwords are: love, sex, secret, and... god.",
		"You wanted to know who I am, Zero Cool? Well, let me explain the New World Order. Governments and corporations need people like you and me. We are Samurai... the Keyboard Cowboys... and all those other people who have no idea what's going on are the cattle... Moooo.",
		"Type \"cookie\", you idiot.",
	},

	"Lord Nikon": []string{
		"Zero Cool? Crashed fifteen hundred and seven computers in one day? Biggest crash in history, front page New York Times August 10th, 1988. I thought you was black man. YO THIS IS ZERO COOL!",
	},

	"Cosmo": []string{
		"There's a war out there, old friend. A world war. And it's not about who's got the most bullets. It's about who controls the information. What we see and hear, how we work, what we think... it's all about the information!",
		"The world isn't run by weapons anymore, or energy, or money. It's run by little ones and zeroes, little bits of data. It's all just electrons.",
	},

	"Martin Bishop": []string{
		"Ah. You're the guys I hear breathing on the other end of my phone.",
	},

	"MRX": []string{
		"Rule 1. No system is safe.",
		"Rule 2. Aim for the impossible.",
		"Rule 3. Have fun in cyberspace and meatspace.",
	},

	"Elon Musk": []string{
		"It's OK to have your eggs in one basket as long as you control what happens to that basket.",
		"I think that's the single best piece of advice: constantly think about how you could be doing things better and questioning yourself.",
		"Some people don't like change, but you need to embrace change if the alternative is disaster.",
		"Any product that needs a manual to work is broken.",
		"I think you should always bear in mind that entropy is not on your side.",
	},
}
