# 🚀 Clickjitsu

*When you need a browser to do your bidding, but you're too lazy to click*

## What is this madness?

Clickjitsu is what happens when you combine:
- A Kubernetes cluster 
- Some questionable life choices
- The burning desire to never click a button manually again

## The Idea

1. You type "buy me a pizza" 
2. Magic happens ✨
3. A robot browser spawns in Kubernetes
4. AI does the clicking for you
5. Pizza appears at your door (results may vary)

## How it works

- You give it a task like "find me the cheapest flight to Mars"
- It spins up a containerized browser in your K8s cluster
- An AI agent takes control and starts clicking around
- You watch in horror/amazement as it navigates the web
- Hopefully it doesn't accidentally buy 500 toothbrushes

## Warning ⚠️

This is a one-day hack. Use at your own risk. Side effects may include:
- Mysterious charges on your credit card
- Your browser signing you up for weird newsletters
- The AI developing sentience and judging your internet habits
- Kubernetes bills that make you question your life choices

## Demo

"Go to Amazon and add 10 rubber ducks to cart" → *chaos ensues*

![example.png](assets/example.png)

## Built With

- [browser-use](https://github.com/browser-use/browser-use) - The AI agent that does the actual clicking magic
- [neko](https://github.com/m1k1o/neko) - For streaming the browser session so you can watch the chaos unfold
- Kubernetes - Because why make things simple when you can make them distributed?
- Go - For the glue that holds this beautiful disaster together

---

*Built with ❤️ and questionable engineering decisions*