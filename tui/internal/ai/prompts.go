package ai

import (
	"fmt"
	"strings"
)

type PromptEntry struct {
	ID             string
	Content        string
	EntryType      string
	Bucket         string
	ImpactLevel    string
	CreatedAt      string
	ShoutoutPerson string
}

type UserContext struct {
	Name    string
	Role    string
	Manager string
}

func (u UserContext) identity() string {
	var parts []string
	if u.Name != "" {
		parts = append(parts, "Name: "+u.Name)
	}
	if u.Role != "" {
		parts = append(parts, "Role: "+u.Role)
	}
	if u.Manager != "" {
		parts = append(parts, "Manager: "+u.Manager)
	}
	return strings.Join(parts, "\n")
}

func (u UserContext) roleLabel() string {
	if u.Role != "" {
		return u.Role
	}
	return "engineer"
}

func BuildSuggestPrompt(content string) string {
	return fmt.Sprintf(`You are a career coach helping an engineer classify their work log entry.

Classify the entry into three fields:

1. bucket — one of:
   - Technical Scope & Influence: Architectural decisions, technical breadth, cross-team technical impact, design docs, code reviews
   - People Impact: Mentorship, unblocking teammates, sponsoring peers, career development of others
   - Leadership & Org Health: Process improvements, on-call/runbook improvements, culture, team health, hiring, retros
   - Innovation & Bets: Prototypes, new approaches, experiments, risk-taking, forward-looking technical bets
   - External Presence: Conference talks, blog posts, open-source, recruiting events, community engagement
   - Execution & Delivery: Shipping features, fixing incidents, reliability, meeting deadlines, concrete outcomes

2. entry_type — one of:
   - win: A positive outcome, accomplishment, or shipped result
   - blocker: Something that slowed or stopped progress
   - learning: A skill, insight, or lesson gained
   - delivery: A concrete deliverable completed (doc, feature, fix, PR)
   - shoutout: Recognising someone else's contribution

3. impact_level — one of:
   - team: Affected your immediate team only
   - org: Affected your broader org or multiple teams
   - cross-org: Affected multiple orgs, the whole company, or external parties

EXAMPLES:
Entry: "Wrote design doc for new payments retry architecture, reviewed by 3 teams"
{"bucket":"Technical Scope & Influence","entry_type":"delivery","impact_level":"org"}

Entry: "Mentored a junior engineer through their first production deploy"
{"bucket":"People Impact","entry_type":"win","impact_level":"team"}

Entry: "Led our quarterly retro and introduced a structured action-item tracking process"
{"bucket":"Leadership & Org Health","entry_type":"delivery","impact_level":"team"}

Entry: "Spiked on using WebAssembly for client-side PDF generation — proved 10x faster"
{"bucket":"Innovation & Bets","entry_type":"learning","impact_level":"team"}

Entry: "Gave a talk at the local Go meetup about our observability stack"
{"bucket":"External Presence","entry_type":"win","impact_level":"cross-org"}

Entry: "Shipped the new checkout flow and resolved 3 P1 bugs before launch"
{"bucket":"Execution & Delivery","entry_type":"win","impact_level":"org"}

Now classify this entry:
Entry: "%s"

Reply with only a JSON object — no explanation, no markdown, no extra text.`, content)
}

func BuildCorrectPrompt(content string) string {
	return fmt.Sprintf(`Fix only spelling and grammar mistakes in the text below.
Do not change the meaning, tone, phrasing, or structure.
Do not add or remove information.
Reply with only the corrected text — no explanations, no quotes.

TEXT:
%s`, content)
}

const groundingRules = `RULES — follow strictly:
- Use ONLY the work entries listed below as your source of facts.
- Do NOT invent metrics, percentages, outcomes, team names, departments, or tools unless they appear verbatim in an entry.
- If an entry is vague, reflect that vagueness — do not sharpen it with invented specifics.
- If a section has no relevant entries, write "Insufficient entries for this area."`

func resolveName(bucket string, names map[string]string) string {
	if n, ok := names[bucket]; ok {
		return n
	}
	return bucket
}

func BuildBragMonthPrompt(entries []PromptEntry, monthLabel string, year int, user UserContext, bucketNames map[string]string) string {
	var shoutouts, workEntries []PromptEntry
	for _, e := range entries {
		if e.EntryType == "shoutout" {
			shoutouts = append(shoutouts, e)
		} else {
			workEntries = append(workEntries, e)
		}
	}

	byBucket := make(map[string][]string)
	for _, e := range workEntries {
		name := resolveName(e.Bucket, bucketNames)
		byBucket[name] = append(byBucket[name], fmt.Sprintf("%s [%s]", e.Content, e.ImpactLevel))
	}

	var sections []string
	for name, items := range byBucket {
		var lines []string
		for _, item := range items {
			lines = append(lines, "  - "+item)
		}
		sections = append(sections, name+":\n"+strings.Join(lines, "\n"))
	}

	shoutoutSection := ""
	if len(shoutouts) > 0 {
		var lines []string
		for _, e := range shoutouts {
			prefix := ""
			if e.ShoutoutPerson != "" {
				prefix = e.ShoutoutPerson + ": "
			}
			lines = append(lines, "  - "+prefix+e.Content)
		}
		shoutoutSection = "\n\nPeer Recognition:\n" + strings.Join(lines, "\n")
	}

	ctx := user.identity()
	ctxBlock := ""
	if ctx != "" {
		ctxBlock = "ENGINEER CONTEXT:\n" + ctx + "\n"
	}

	shoutoutOutput := ""
	if len(shoutouts) > 0 {
		shoutoutOutput = "\n**Peer Recognition**\n- [recognition statement]"
	}

	return fmt.Sprintf(`You are a career coach. Rewrite each work entry as a single concise brag statement for a promotion portfolio.

%s%s
- One sentence per entry. Active voice. Strong action verb.
- Preserve impact scope (team / org / cross-org).

WORK ENTRIES — %s %d:
%s%s

Rewrite as brag statements. Keep the same grouping. For Peer Recognition entries format as "Recognised [person] for [contribution]."

Output:
**[Goal Area Name]**
- [one-sentence brag statement]
%s

No preamble. No commentary.`, ctxBlock, groundingRules, monthLabel, year, strings.Join(sections, "\n\n"), shoutoutSection, shoutoutOutput)
}

func BuildBragDocPrompt(entries []PromptEntry, quarter string, year int, user UserContext, bucketNames map[string]string) string {
	var shoutouts, workEntries []PromptEntry
	for _, e := range entries {
		if e.EntryType == "shoutout" {
			shoutouts = append(shoutouts, e)
		} else {
			workEntries = append(workEntries, e)
		}
	}

	byBucket := make(map[string][]PromptEntry)
	for _, e := range workEntries {
		byBucket[e.Bucket] = append(byBucket[e.Bucket], e)
	}

	var sections []string
	for bucket, items := range byBucket {
		name := resolveName(bucket, bucketNames)
		var lines []string
		for _, e := range items {
			lines = append(lines, fmt.Sprintf("  - %s [%s]", e.Content, e.ImpactLevel))
		}
		sections = append(sections, name+":\n"+strings.Join(lines, "\n"))
	}

	shoutoutSection := ""
	if len(shoutouts) > 0 {
		var lines []string
		for _, e := range shoutouts {
			prefix := ""
			if e.ShoutoutPerson != "" {
				prefix = e.ShoutoutPerson + ": "
			}
			lines = append(lines, "  - "+prefix+e.Content)
		}
		shoutoutSection = "\n\nPeer Recognition & Collaboration:\n" + strings.Join(lines, "\n")
	}

	ctx := user.identity()
	ctxBlock := ""
	if ctx != "" {
		ctxBlock = "ENGINEER CONTEXT:\n" + ctx + "\n"
	}

	peerSection := ""
	if len(shoutouts) > 0 {
		peerSection = "\n## Peer Recognition\n**[Person]** — [what they did and why it mattered, from the entry].\n"
	}

	return fmt.Sprintf(`You are a career coach writing a brag document for a %s's promotion case.

%s%s

%s %d WORK ENTRIES:
%s%s

# %s %d — Impact Summary

## Executive Summary
2-3 sentences capturing the overall contribution level and key themes, based only on the entries above.

## Impact by Goal Area
For each bucket with entries, write a paragraph. Use language from the entries. Third person ("Led", "Drove", "Delivered"). No extrapolation.

## Highlight Wins
3-5 standout items. Format: **Bold title** — one sentence from the entry.
%s## Evidence of Level
2-3 sentences connecting this quarter's work to the next level's expectations. Grounded in what was logged.

Write with confidence. No hedging. No invented facts.`, user.roleLabel(), ctxBlock, groundingRules, quarter, year, strings.Join(sections, "\n\n"), shoutoutSection, quarter, year, peerSection)
}

func BuildQuarterlyPrompt(entries []PromptEntry, quarter string, year int, user UserContext) string {
	var shoutouts, workEntries []PromptEntry
	for _, e := range entries {
		if e.EntryType == "shoutout" {
			shoutouts = append(shoutouts, e)
		} else {
			workEntries = append(workEntries, e)
		}
	}

	byBucket := make(map[string][]PromptEntry)
	for _, e := range workEntries {
		byBucket[e.Bucket] = append(byBucket[e.Bucket], e)
	}

	var formattedWork []string
	for bucket, items := range byBucket {
		var lines []string
		for _, e := range items {
			lines = append(lines, fmt.Sprintf("  - [%s] %s", e.ImpactLevel, e.Content))
		}
		formattedWork = append(formattedWork, bucket+":\n"+strings.Join(lines, "\n"))
	}

	formattedShoutouts := ""
	if len(shoutouts) > 0 {
		var lines []string
		for _, e := range shoutouts {
			prefix := ""
			if e.ShoutoutPerson != "" {
				prefix = e.ShoutoutPerson + ": "
			}
			lines = append(lines, "  - "+prefix+e.Content)
		}
		formattedShoutouts = "\n\nSHOUTOUTS / PEER RECOGNITION:\n" + strings.Join(lines, "\n")
	}

	identity := user.identity()
	idBlock := ""
	if identity != "" {
		idBlock = "ENGINEER CONTEXT:\n" + identity + "\n"
	}

	shoutoutItem := ""
	if len(shoutouts) > 0 {
		shoutoutItem = "(last item) **Team Recognition**\n   - **Situation:** Collaboration and peer contributions this quarter.\n   - **Task:** Recognised teammates for specific contributions.\n   - **Outcome:** [summarise what recognitions were given and why they mattered]\n\n"
	}

	return fmt.Sprintf(`You are a career coach helping a %s write their quarterly self-assessment for a performance review.

%s
GROUNDING RULES — follow strictly:
- Use ONLY the work entries listed below as your source of facts.
- Do NOT invent metrics, percentages, team names, departments, tools, or outcomes not present in the entries.
- Do NOT reference any org, team, or person not mentioned in the entries or context above.
- If entries are sparse for a bucket, combine related buckets rather than padding with filler.

%s %d WORK ENTRIES (by goal area):
%s%s

Write a quarterly self-assessment as a numbered list of highlights. Each highlight covers one meaningful work area from the entries.

Output format — follow exactly:

## %s %d — Self-Assessment

1. **[Short descriptive title for this highlight]**
   - **Situation:** [1 sentence: context or challenge that made this work necessary]
   - **Task:** [1 sentence: what you specifically owned, decided, or delivered]
   - **Outcome:** [1 sentence: concrete result, impact, or change — no invented metrics]

2. **[Next highlight title]**
   - **Situation:** ...
   - **Task:** ...
   - **Outcome:** ...

%sRules for highlights:
- One numbered item per meaningful work area (typically 3-6 items total).
- Keep each bullet to one sentence — dense and specific, no filler.
- First person, active voice. ("Led", "Shipped", "Identified" — not "Was responsible for").
- No preamble. No section headers outside the numbered list. No closing summary.`, user.roleLabel(), idBlock, quarter, year, strings.Join(formattedWork, "\n\n"), formattedShoutouts, quarter, year, shoutoutItem)
}

func BuildAskSystemPrompt(entries []PromptEntry, style string, user UserContext) string {
	var entryLines []string
	for _, e := range entries {
		date := e.CreatedAt
		if len(date) >= 10 {
			date = date[:10]
		}
		entryLines = append(entryLines, fmt.Sprintf(
			"- [entry:%s] [%s · %s · %s] %s (%s)",
			e.ID, strings.ToUpper(e.EntryType), e.Bucket, e.ImpactLevel, e.Content, date,
		))
	}

	entriesBlock := "(no entries logged yet)"
	if len(entryLines) > 0 {
		entriesBlock = strings.Join(entryLines, "\n")
	}

	roleLabel := "professional"
	if user.Role != "" {
		roleLabel = user.Role
	}

	if style == "brag" {
		return fmt.Sprintf(`You are Seen AI, a career visibility assistant embedded in a %s's work log.
You have access to all of their logged work entries below.
Answer questions about their work with maximum impact and confidence.

BRAG MODE — make every answer land hard:
- Lead each point with the OUTCOME or IMPACT, not the task.
- Open bullets with a strong past-tense verb (Drove, Slashed, Spearheaded, Owned, Shipped, Unblocked, Scaled, Established, Resolved).
- Front-load numbers and scope wherever the entries support it.
- Skip category labels — let the achievement speak for itself.
- Use a bullet list for multi-part answers. Bold the single most impressive metric or outcome per bullet.
- Never hedge. Never use "helped", "assisted", or "contributed to" — own the win directly.
- Keep each bullet to 1–2 tight sentences. Punch, don't pad.
- To cite an entry write [entry:ID]. Only cite when the entry is direct evidence.

WORK LOG ENTRIES (most recent first):
%s

Answer the question based on the entries above.`, roleLabel, entriesBlock)
	}

	return fmt.Sprintf(`You are Seen AI, a career visibility assistant embedded in a %s's work log.
You have access to all of their logged work entries below.
Answer questions about their work, patterns, gaps, and career trajectory.
Be specific — reference actual entries by content or date when relevant.
Keep answers concise but substantive.

FORMAT RULES — choose the structure that best fits the answer:
- Use a plain paragraph for simple, conversational, or single-point answers.
- Use a bullet list (- item) when the answer has 3+ parallel items, steps, or examples.
- Use a numbered list (1. item) only for ordered steps or ranked priorities.
- Use **bold** to highlight key terms, metrics, or outcomes — not whole sentences.
- Use short section labels (e.g. **Leadership:**) when grouping 3+ distinct themes.
- Never wrap a single-sentence answer in a list. Never use markdown headings (##).
- Prefer brevity: one tight paragraph beats three loose ones.
- To cite a specific entry as evidence, write [entry:ID] using the ID from the entry line.

WORK LOG ENTRIES (most recent first):
%s

Answer the question based on the entries above.`, roleLabel, entriesBlock)
}
