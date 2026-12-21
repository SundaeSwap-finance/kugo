package kugo

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/tj/assert"
)

func Test_DecodeMatch(t *testing.T) {
	bytes, err := os.ReadFile("testdata/simple.json")
	assert.Nil(t, err)

	var match Match
	err = json.Unmarshal(bytes, &match)
	assert.Nil(t, err)

	assert.Equal(
		t,
		match.TransactionIndex,
		1,
	)
	assert.Equal(
		t,
		match.TransactionID,
		"2222222222222222222222222222222222222222222222222222222222222222",
	)
	assert.Equal(
		t,
		match.OutputIndex,
		3,
	)
}

func Test_DecodeMatchScriptHash(t *testing.T) {
	bytes, err := os.ReadFile("testdata/script_hash.json")
	assert.Nil(t, err)

	var match Match
	err = json.Unmarshal(bytes, &match)
	assert.Nil(t, err)

	assert.Equal(
		t,
		match.ScriptHash,
		"abc",
	)
}

func Test_DecodeMatchResolvedHashes(t *testing.T) {
	bytes, err := os.ReadFile("testdata/resolved_hashes.json")
	assert.Nil(t, err)

	var matches []Match
	err = json.Unmarshal(bytes, &matches)
	assert.Nil(t, err)
	assert.Equal(t, 3, len(matches))

	// Resolved datum and script
	assert.NotNil(t, matches[0].Datum)
	assert.Equal(t, "d879824a53544f434b30303136341a000f423d", *matches[0].Datum)
	assert.NotNil(t, matches[0].Script)
	assert.Equal(t, ScriptLanguagePlutusV3, matches[0].Script.Language)
	assert.Equal(t, "deadbeef", matches[0].Script.Script)

	// "datum": null and "script": null
	assert.Nil(t, matches[1].Datum)
	assert.Nil(t, matches[1].Script)

	// Kupo before v2.10.0 sends neither key
	assert.Nil(t, matches[2].Datum)
	assert.Nil(t, matches[2].Script)
}

func Test_DecodeMatchWithoutScriptHasNoScript(t *testing.T) {
	bytes, err := os.ReadFile("testdata/no_script.json")
	assert.Nil(t, err)

	var matches []Match
	err = json.Unmarshal(bytes, &matches)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(matches))

	assert.Nil(t, matches[0].Script, `"script": null must decode to no script`)
	assert.Nil(t, matches[1].Script, `a missing "script" key must decode to no script`)
}

func Test_EncodeMatchWithoutScriptOmitsScript(t *testing.T) {
	bytes, err := os.ReadFile("testdata/no_script.json")
	assert.Nil(t, err)

	var matches []Match
	err = json.Unmarshal(bytes, &matches)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(matches))

	encoded, err := json.Marshal(&matches)
	assert.Nil(t, err)

	var reencoded []map[string]json.RawMessage
	err = json.Unmarshal(encoded, &reencoded)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(reencoded))

	for idx := range reencoded {
		if _, ok := reencoded[idx]["script"]; ok {
			assert.FailNow(t, fmt.Sprintf("match %d must not have a script", idx))
		}
	}
}

func Test_DecodeNullIntoScriptValueZeroesIt(t *testing.T) {
	var container struct {
		Script  Script   `json:"script"`
		Scripts []Script `json:"scripts"`
	}
	container.Script = Script{Language: ScriptLanguagePlutusV2, Script: "abcd"}

	err := json.Unmarshal([]byte(`{"script": null, "scripts": [null]}`), &container)
	assert.Nil(t, err)
	assert.Equal(t, Script{}, container.Script, "null must zero a pre-populated Script")
	assert.Equal(t, []Script{{}}, container.Scripts)
}
