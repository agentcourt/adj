// Package pimodel builds Pi models.json entries for Pi agents that the court
// launches.
package pimodel

// MaxOutputTokens is the per-response output limit for a Pi council member or
// juror whose request specification sets none.  It equals the maxTokens default
// in Pi's docs/models-configuration.md.
const MaxOutputTokens = 16384
