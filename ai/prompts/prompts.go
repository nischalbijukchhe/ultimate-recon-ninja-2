package prompts

import "fmt"

// PromptVersion tracks prompt template versions
const PromptVersion = "1.0"

// WordlistGenerationPrompt generates a prompt for wordlist generation
func WordlistGenerationPrompt(domain string, existingSubdomains []string, industry string) string {
	existingContext := ""
	if len(existingSubdomains) > 0 {
		existingContext = "\n\nExisting subdomains found:\n"
		for i, sub := range existingSubdomains {
			if i >= 10 { // Limit to first 10 for context
				existingContext += "... and more\n"
				break
			}
			existingContext += "- " + sub + "\n"
		}
	}

	industryContext := ""
	if industry != "" {
		industryContext = fmt.Sprintf("\n\nIndustry context: %s", industry)
	}

	return fmt.Sprintf(`You are a subdomain enumeration expert. Generate a focused wordlist of potential subdomain names for the domain "%s".

Requirements:
- Generate 50-100 realistic subdomain names
- Base suggestions on common patterns: api, www, mail, ftp, admin, test, dev, staging, prod, etc.
- Consider industry-specific terms if relevant
- Include variations: short names, abbreviations, common prefixes/suffixes
- Output ONLY the subdomain names, one per line
- Do NOT include the root domain (just the subdomain prefix)
- Do NOT include explanations or comments
- Prioritize high-probability names first%s%s

Generate the wordlist now:`, domain, existingContext, industryContext)
}

// PatternInferencePrompt generates a prompt for pattern inference
func PatternInferencePrompt(domain string, discoveredSubdomains []string) string {
	subdomainList := ""
	for i, sub := range discoveredSubdomains {
		if i >= 20 { // Limit context
			subdomainList += "... and more\n"
			break
		}
		// Extract prefix
		prefix := extractPrefix(sub, domain)
		subdomainList += "- " + prefix + "\n"
	}

	return fmt.Sprintf(`Analyze the following subdomains discovered for "%s" and identify naming patterns:

%s

Identify:
1. Common prefixes (e.g., api-, admin-, test-)
2. Naming conventions (e.g., environment names, service names)
3. Patterns (e.g., numbered sequences, abbreviations)
4. Industry-specific terms

Based on these patterns, suggest 30-50 additional subdomain names that likely exist but haven't been discovered yet.

Output format:
- List only the subdomain prefixes (without the root domain)
- One per line
- No explanations`, domain, subdomainList)
}

// NoiseFilteringPrompt generates a prompt for filtering noise
func NoiseFilteringPrompt(subdomain string, domain string, context string) string {
	return fmt.Sprintf(`Evaluate if this subdomain is likely legitimate or noise:

Subdomain: %s
Root Domain: %s
Context: %s

Respond with ONLY "legitimate" or "noise" (no other text).

Is this subdomain legitimate?`, subdomain, domain, context)
}

// RecursiveMutationPrompt generates a prompt for recursive mutation
func RecursiveMutationPrompt(domain string, parentSubdomain string, discoveredSubdomains []string) string {
	context := ""
	if len(discoveredSubdomains) > 0 {
		context = "\n\nAlready discovered:\n"
		for i, sub := range discoveredSubdomains {
			if i >= 10 {
				context += "...\n"
				break
			}
			context += "- " + sub + "\n"
		}
	}

	return fmt.Sprintf(`Given the parent subdomain "%s" for domain "%s", suggest potential child subdomains.

For example, if "api.example.com" exists, suggest:
- api-staging.example.com
- api-v1.example.com
- api-dev.example.com
- etc.

Generate 20-30 realistic child subdomain suggestions.%s

Output only the subdomain prefixes (without root domain), one per line:`, parentSubdomain, domain, context)
}

// extractPrefix extracts the subdomain prefix from a full subdomain
func extractPrefix(subdomain, domain string) string {
	if !contains(subdomain, domain) {
		return subdomain
	}
	prefix := subdomain[:len(subdomain)-len(domain)-1] // Remove ".domain"
	return prefix
}

// contains checks if a string contains another (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && s[len(s)-len(substr)-1:] == "."+substr))
}
