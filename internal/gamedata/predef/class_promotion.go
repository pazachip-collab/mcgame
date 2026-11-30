// Open-sourced by BaoLT

// Class-rank promotion quests (cl: 1 Sơ Cấp, 2 Trung Cấp, 3 Cao Cấp,
// 4 Chuyên Gia, 5 Tông Sư). TBL_QUEST marks the finishing quest of each
// promotion chain through aScriptText ("Sơ cấp nghề", "Trung cấp nghề",
// "Cao cấp nghề", "Chuyên gia", "Tông sư"); those are the only quests that
// change cl. Type 3 (QUEST_TYPE_CLASS) quests are the repeatable class jobs
// such as "Bắt Pet" and "Tìm Vật Tư" and never promote.
package predef

var classPromotionQuestRank = map[int]int{
	686:  1,
	687:  1,
	688:  1,
	689:  1,
	690:  1,
	691:  1,
	677:  2,
	2471: 3,
	4045: 4,
	5414: 5,
}

func ClassPromotionRank(questID int) (int, bool) {
	rank, ok := classPromotionQuestRank[questID]
	return rank, ok
}
