package main

import "testing"

func TestDecodeGameReusesBuiltInRuleSets(Test *testing.T) {
	OriginalConfig := CurrentAppConfig
	Test.Cleanup(func() { CurrentAppConfig = OriginalConfig })
	CurrentAppConfig = DefaultConfig

	Collection := NewCollection()
	SavedGame := CggGame{
		Width: 9, Height: 9, Players: 2,
		RootNode: CggNode{Kind: "Root", NextStonePlacer: 1},
	}
	for Index := range ProtectedRuleSets {
		BuiltIn := &ProtectedRuleSets[Index]
		SavedGame.RuleSet = EncodeRuleSet(BuiltIn)
		Game, Err := DecodeGame(SavedGame, Collection)
		if Err != nil {
			Test.Fatal(Err)
		}
		if Game.RuleSet != BuiltIn {
			Test.Errorf("loading %q did not reuse its built-in ruleset", BuiltIn.Names[0])
		}
	}

	Collection.CurrentGameH = Collection.CollectionNode.Children[0].Board.Hist
	Window := &GoWin{Coll: Collection}
	Shown := Window.CalculateScoreDetails().ShownRuleSets
	if len(Shown) != len(DefaultConfig.ShownProtectedRuleSetNames) || RuleSetDisplayName(Shown[0], Shown) != "Chinese" {
		Test.Fatal("expected the default score rows with a single unsuffixed Chinese ruleset")
	}

	SavedGame.RuleSet = EncodeRuleSet(&ProtectedRuleSets[0])
	SavedGame.RuleSet.Prisoners = 1
	Variant, Err := DecodeGame(SavedGame, Collection)
	if Err != nil {
		Test.Fatal(Err)
	}
	if Variant.RuleSet == &ProtectedRuleSets[0] || Variant.RuleSet.Prisoners != 1 {
		Test.Fatal("a custom ruleset sharing the Chinese name should keep its saved scoring")
	}
}

func TestDecodeGameReusesIdenticalLoadedRuleSets(Test *testing.T) {
	GameCollection := NewCollection()
	Game := CggGame{
		Width: 9, Height: 9, Players: 2,
		RuleSet: CggRuleSet{
			Names:                  []string{"Test Custom", "Test Alias"},
			NonRepetitionRules:     []string{"SituationalSuperKo"},
			StonePlacementsPerMove: 1,
		},
		RootNode: CggNode{Kind: "Root", NextStonePlacer: 1},
	}
	LoadRuleSet := func(SavedGame CggGame, Collection *Collection) *RuleSet {
		Test.Helper()
		History, Err := DecodeGame(SavedGame, Collection)
		if Err != nil {
			Test.Fatal(Err)
		}
		return History.RuleSet
	}

	First := LoadRuleSet(Game, GameCollection)
	Game.RuleSet.NonRepetitionRules = []string{"BasicKo", "SituationalSuperKo"}
	if LoadRuleSet(Game, GameCollection) != First {
		Test.Error("expected identical rulesets to be shared within a collection")
	}
	if LoadRuleSet(Game, NewCollection()) != First {
		Test.Error("expected identical rulesets to be shared across collections")
	}

	ChangedScoring := Game
	ChangedScoring.RuleSet.Prisoners = 1
	Renamed := Game
	Renamed.RuleSet.Names = []string{"Other Test Custom", "Test Alias"}
	ChangedAlias := Game
	ChangedAlias.RuleSet.Names = []string{"Test Custom", "Other Test Alias"}
	ChangedPolicy := Game
	ChangedPolicy.RuleSet.NonRepetitionRules = []string{"SituationalSuperKo", "NoResult"}
	for _, Variant := range []CggGame{ChangedScoring, Renamed, ChangedAlias, ChangedPolicy} {
		if LoadRuleSet(Variant, GameCollection) == First {
			Test.Errorf("different ruleset was merged: %+v", Variant.RuleSet)
		}
	}
}
