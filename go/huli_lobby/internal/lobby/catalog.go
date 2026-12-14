package lobby

import (
	"fmt"
	"time"
)

type FairPlayPolicy struct {
	ZeroPayToWin                bool `json:"zeroPayToWin"`
	StaminaUnlimited            bool `json:"staminaUnlimited"`
	GachaForPowerForbidden      bool `json:"gachaForPowerForbidden"`
	ForcedInterstitialForbidden bool `json:"forcedInterstitialForbidden"`
	PassNeverExpires            bool `json:"passNeverExpires"`
}

func DefaultFairPlayPolicy() FairPlayPolicy {
	return FairPlayPolicy{
		ZeroPayToWin:                true,
		StaminaUnlimited:            true,
		GachaForPowerForbidden:      true,
		ForcedInterstitialForbidden: true,
		PassNeverExpires:            true,
	}
}

type ShopItem struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Category         string `json:"category"`         // dlc, ad_free_card, skin, room_theme, resonance_fx, damage_skin, banner, mvp_pose, avatar_frame, emote_pack, formation_sigil, share_card_skin, pass, celebration_firework, loadout_slot, replay_slot
	Tier             string `json:"tier"`             // pc_console_dlc, minigame_web, cosmetic, never_expire_pass, convenience_perm
	Currency         string `json:"currency"`         // "coins" (free-earnable) or "jades" (real top-up / official IAP, 1 CNY = 10 jades)
	PriceCoins       int    `json:"priceCoins"`       // cosmetic coins earned in-game (0 for real-currency-only items)
	PriceJades       int    `json:"priceJades"`       // official Spirit Jades (real currency, never minted by free passes/fireworks)
	PriceCNY         int    `json:"priceCny"`         // fen (transparent fixed price)
	CombatBonus      int    `json:"combatBonus"`      // HARD INVARIANT: MUST BE 0
	IsGacha          bool   `json:"isGacha"`          // HARD INVARIANT: MUST BE FALSE
	TeamSharedVisual bool   `json:"teamSharedVisual"` // True if whole party sees theme/effect
	NeverExpires     bool   `json:"neverExpires"`
	SeasonReset      bool   `json:"seasonReset"` // HARD INVARIANT: FALSE for passes
	Giftable         bool   `json:"giftable"`
	IconKey          string `json:"iconKey"`
	Description      string `json:"description"`
}

type JadeTopupPack struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Jades      int    `json:"jades"`
	PriceCNY   int    `json:"priceCny"` // fen
	CombatBonus int   `json:"combatBonus"`
}

type CelebrationTierDef struct {
	ItemID          string `json:"itemId"`
	Name            string `json:"name"`
	PriceJades      int    `json:"priceJades"`
	DurationSeconds int    `json:"durationSeconds"`
	FortunePoints   int    `json:"fortunePoints"`
	VisualBuffID    string `json:"visualBuffId"`
	VisualBuffName  string `json:"visualBuffName"`
	VisualBuffSecs  int    `json:"visualBuffSecs"`
	Kind            string `json:"kind"` // cracker, lion_dance, grand_sky
}

type FortuneMilestoneDef struct {
	Points       int    `json:"points"`
	RewardItemID string `json:"rewardItemId"`
	RewardName   string `json:"rewardName"`
	SlotLabel    string `json:"slotLabel"`
}

type SpiritChronicleEntry struct {
	SpiritID    string   `json:"spiritId"`
	Title       string   `json:"title"`
	Origin      string   `json:"origin"`
	Personality string   `json:"personality"`
	Story       string   `json:"story"`
	Anecdote    string   `json:"anecdote"`
	VoiceLines  []string `json:"voiceLines"`
	SkinID      string   `json:"skinId"`
	CombatBonus int      `json:"combatBonus"` // Always 0: pure narrative/collection
}

type PassTier struct {
	Tier         int    `json:"tier"`
	RequiredXP   int    `json:"requiredXp"`
	RewardItemID string `json:"rewardItemId"`
	RewardName   string `json:"rewardName"`
	RewardCoins  int    `json:"rewardCoins"`
	CombatBonus  int    `json:"combatBonus"` // HARD INVARIANT: MUST BE 0
}

type PassVolumeDef struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	PriceJades   int        `json:"priceJades"`
	PriceCoins   int        `json:"priceCoins"` // 0: real-currency unlock prevents free-coin infinite pass loop
	NeverExpires bool       `json:"neverExpires"` // HARD INVARIANT: TRUE
	SeasonReset  bool       `json:"seasonReset"`  // HARD INVARIANT: FALSE
	CombatBonus  int        `json:"combatBonus"`  // HARD INVARIANT: 0
	Description  string     `json:"description"`
	Tiers        []PassTier `json:"tiers"`
}

type CosmeticBundleDef struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Currency    string   `json:"currency"` // "coins" or "jades"
	ItemIDs     []string `json:"itemIds"`
	DiscountBps int      `json:"discountBps"` // 8500 = 85% (15% off missing items only)
	CombatBonus int      `json:"combatBonus"` // HARD INVARIANT: 0
	Description string   `json:"description"`
}

type FestivalBoxDef struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	GrantMode          string   `json:"grantMode"` // CHOOSE_ONE (never gacha!)
	PriceCoins         int      `json:"priceCoins"`
	OriginalPriceCoins int      `json:"originalPriceCoins"`
	OptionItemIDs      []string `json:"optionItemIds"`
	StartUnix          int64    `json:"startUnix"` // 0 = always active
	EndUnix            int64    `json:"endUnix"`   // 0 = no end
	CombatBonus        int      `json:"combatBonus"`
	Description        string   `json:"description"`
}

type VowMeta struct {
	Bit         int    `json:"bit"`
	Mask        int    `json:"mask"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CombatBonus int    `json:"combatBonus"`
}

type SpiritMeta struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Role            string   `json:"role"`
	PortraitKey     string   `json:"portraitKey"`
	Description     string   `json:"description"`
	SkillNames      []string `json:"skillNames"`
	DefaultOpening  string   `json:"defaultOpening"`
	DefaultPassive1 string   `json:"defaultPassive1"`
	DefaultPassive2 string   `json:"defaultPassive2"`
}

type OpeningSkillMeta struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CombatBonus int    `json:"combatBonus"` // 0: free tactical choice
}

type PassiveSkillMeta struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	ExclusiveGroup string `json:"exclusiveGroup"` // offense, defense, support, pursuit
	Description    string `json:"description"`
	CombatBonus    int    `json:"combatBonus"` // 0: free tactical choice
}

type FormationMeta struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Element     string `json:"element"`
	Description string `json:"description"`
}

type WeeklyWuXingMeta struct {
	ID            string `json:"id"`
	Element       string `json:"element"`
	Name          string `json:"name"`
	IncentiveDesc string `json:"incentiveDesc"`
	ChallengeDesc string `json:"challengeDesc"`
	BonusCoinsPct int    `json:"bonusCoinsPct"`
}

type SeasonalThemeMeta struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ThemeDesc    string `json:"themeDesc"`
	ZeroFomoNote string `json:"zeroFomoNote"`
	CombatBonus  int    `json:"combatBonus"` // 0: zero P2W
}

type RegionMeta struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	PlateKey string `json:"plateKey"`
}

type AchievementDef struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	RewardCoins int    `json:"rewardCoins"`
}

var LaunchSpirits = []SpiritMeta{
	{
		ID: "char_001", Name: "葫小满", Role: "dps",
		PortraitKey:     "delivery/characters/char_001-master-1536.png",
		Description:     "青玉剑诀主攻仙灵，擅长破绽叠层与玄镜破甲打断首领蓄力，零抽卡门槛。",
		SkillNames:      []string{"青葫灵击", "青玉剑诀", "乾坤葫阵", "玄镜破甲斩"},
		DefaultOpening:  "open_gourd_omen",
		DefaultPassive1: "pas_break_edge",
		DefaultPassive2: "pas_pursuit_vulnerable",
	},
	{
		ID: "char_002", Name: "桃枝", Role: "aoe",
		PortraitKey:     "delivery/characters/char_002-master-1536.png",
		Description:     "桃华群攻铺破绽、春风净邪驱散与花影迷踪拉条蚀劲。",
		SkillNames:      []string{"桃木点枝", "桃华绽放", "春风净邪", "花影迷踪步"},
		DefaultOpening:  "open_spring_blossom",
		DefaultPassive1: "pas_breaker_wrath",
		DefaultPassive2: "pas_pursuit_break",
	},
	{
		ID: "char_003", Name: "砚山", Role: "tank",
		PortraitKey:     "delivery/characters/char_003-master-1536.png",
		Description:     "玄砚嘲讽压蓄力、青玉稳心护盾与山岳反震壁垒，守护全队阵线。",
		SkillNames:      []string{"玄砚重击", "玄砚镇岳", "青玉护佑", "山岳反震壁"},
		DefaultOpening:  "open_qingxin_barrier",
		DefaultPassive1: "pas_iron_counter",
		DefaultPassive2: "pas_pursuit_break",
	},
	{
		ID: "char_004", Name: "铃溪", Role: "healer",
		PortraitKey:     "delivery/characters/char_004-master-1536.png",
		Description:     "清铃灵泉急救、净莲驱散与生生不息免死回生印，稳定团队续航。",
		SkillNames:      []string{"清铃水波", "灵泉回春", "净莲祈福", "生生不息印"},
		DefaultOpening:  "open_qingxin_barrier",
		DefaultPassive1: "pas_healing_shield",
		DefaultPassive2: "pas_guard_resonance",
	},
}

var FreeOpeningCatalog = []OpeningSkillMeta{
	{ID: "open_qingxin_barrier", Name: "清心玄罩", Description: "每波开场全队 1 层控制免疫 + 160 护盾"},
	{ID: "open_gourd_omen", Name: "青葫先机", Description: "每波开场主目标预挂 1 层破绽 + 队伍 +1 灵火"},
	{ID: "open_spring_blossom", Name: "春风拂阵", Description: "每波开场全队行动条 +150 抢先手"},
	{ID: "open_mirror_copy", Name: "玄镜映法", Description: "每波开场首技能耗火 -1 且团队共鸣 +16"},
}

var FreePassiveCatalog = []PassiveSkillMeta{
	{ID: "pas_break_edge", Name: "连击破绽", ExclusiveGroup: "offense", Description: "主动命中叠穿防蓄势（每回合限+1，上限5层，每层穿防+5%）"},
	{ID: "pas_breaker_wrath", Name: "破盾裂甲", ExclusiveGroup: "offense", Description: "攻击带护盾或明牌蓄力的敌方伤害 +24%"},
	{ID: "pas_iron_counter", Name: "受击蓄势", ExclusiveGroup: "defense", Description: "受击叠铁意（每回合限+1，上限5层，每层盾与反击+12%）"},
	{ID: "pas_guard_resonance", Name: "化劲归元", ExclusiveGroup: "defense", Description: "守势/反震壁抵挡敌方攻击时全队回 +1 灵火与 +14 共鸣"},
	{ID: "pas_healing_shield", Name: "疗盾厚泽", ExclusiveGroup: "support", Description: "溢出治疗的 50% 自动转为护盾"},
	{ID: "pas_cleanse_haste", Name: "净灵流风", ExclusiveGroup: "support", Description: "成功驱散减益/禁锢时额外回 8% 气血并 +10 共鸣"},
	{ID: "pas_pursuit_vulnerable", Name: "破绽追击印", ExclusiveGroup: "pursuit", Description: "队友将敌方破绽叠至 >=3 层时自动追击飞剑（每回合限1次）"},
	{ID: "pas_pursuit_break", Name: "蓄力断阵印", ExclusiveGroup: "pursuit", Description: "首领明牌蓄力时自动扰阵打击并挂 1 层破绽（每回合限1次）"},
}

var FreeFormationCatalog = []FormationMeta{
	{ID: "tianfu", Name: "天覆阵", Element: "metal", Description: "全队攻击 +8%，每 3 次友方行动召唤天雷补伤"},
	{ID: "dizai", Name: "地载阵", Element: "earth", Description: "全队防御 +12%，每波开场全队护盾 +120"},
	{ID: "fengyang", Name: "风扬阵", Element: "wood", Description: "每波开场全队行动条 +120 抢先手"},
	{ID: "yunchui", Name: "云垂阵", Element: "water", Description: "全队治疗与护盾效果 +14%"},
	{ID: "huyi", Name: "虎翼阵", Element: "fire", Description: "破绽每层增伤额外 +3%，共鸣充能 +10%"},
}

var WeeklyWuXingSchedule = []WeeklyWuXingMeta{
	{
		ID: "wuxing_metal", Element: "metal", Name: "金周 · 锐金破势",
		IncentiveDesc: "攻击带【破绽】敌方时暴击/增伤 +18%",
		ChallengeDesc: "敌方入场自带 8% 锐金护盾",
		BonusCoinsPct: 10,
	},
	{
		ID: "wuxing_wood", Element: "wood", Name: "木周 · 青木生发",
		IncentiveDesc: "驱散或治疗友方时额外 +6 乾坤共鸣",
		ChallengeDesc: "首领每 3 次行动自我回复 5% 气血",
		BonusCoinsPct: 10,
	},
	{
		ID: "wuxing_water", Element: "water", Name: "水周 · 灵水易势",
		IncentiveDesc: "每 2 轮交替触发【灵气激荡(技能耗火-1)】与【剑意锋芒(普攻+30%)】",
		ChallengeDesc: "敌方行动条推进速度 +8%",
		BonusCoinsPct: 10,
	},
	{
		ID: "wuxing_fire", Element: "fire", Name: "火周 · 离火焚阵",
		IncentiveDesc: "乾坤共鸣阵伤害 +25%，每次友方行动额外 +4 共鸣",
		ChallengeDesc: "敌方攻击力 +10%",
		BonusCoinsPct: 10,
	},
	{
		ID: "wuxing_earth", Element: "earth", Name: "土周 · 厚土镇岳",
		IncentiveDesc: "【守势】或反震壁抵挡攻击时，全队获 120 护盾并下击增伤 +10%",
		ChallengeDesc: "首领明牌蓄力大招威力 +12%",
		BonusCoinsPct: 10,
	},
}

var AutoCycleSeasonalThemes = []SeasonalThemeMeta{
	{
		ID: "season_spring_fortune", Name: "迎春纳福季",
		ThemeDesc:    "自动循环主题季：联机游历享五行词缀外观币 +10%，永不过期通行证满级溢出可兑换往季外观追忆币。",
		ZeroFomoNote: "绝无绝版焦虑：所有主题按日历自动循环，往季纯外观可随时用游历溢出经验追忆兑换。",
	},
	{
		ID: "season_peach_rain", Name: "桃溪青雨季",
		ThemeDesc:    "自动循环主题季：鼓励灵泉、净莲与桃华破绽协作，0 数值售卖。",
		ZeroFomoNote: "绝无绝版焦虑：通行证永久有效，溢出经验自动累计追忆币。",
	},
	{
		ID: "season_moon_lotus", Name: "月莲清暑季",
		ThemeDesc:    "自动循环主题季：清凉月莲秘境风物，随时上线打两局即可推进进度。",
		ZeroFomoNote: "绝无绝版焦虑：不设每日打卡，回归零掉队。",
	},
	{
		ID: "season_cloud_autumn", Name: "云峰问道季",
		ThemeDesc:    "自动循环主题季：五行阵法与无尽试炼自由切磋，随时撤离保留全部收益。",
		ZeroFomoNote: "绝无绝版焦虑：全赛季自动轮回，零人工排期断档。",
	},
}

var LaunchRegions = []RegionMeta{
	{ID: "huliyun", Name: "葫云观", PlateKey: "delivery/scenes/bg-battle-huliyun.png"},
	{ID: "taoxi", Name: "桃溪桥畔", PlateKey: "delivery/scenes/bg-battle-peach.png"},
	{ID: "qinghuang", Name: "青篁石庭", PlateKey: "delivery/scenes/bg-battle-qinghuang.png"},
	{ID: "mozhao", Name: "墨沼石台", PlateKey: "delivery/scenes/bg-battle-inkmarsh.png"},
	{ID: "yuelian", Name: "月莲池", PlateKey: "delivery/scenes/bg-battle-moonlotus.png"},
	{ID: "yunfeng", Name: "云峰灵台", PlateKey: "delivery/scenes/bg-battle-yunfeng.png"},
}

var JadeTopupCatalog = []JadeTopupPack{
	{ID: "topup_1", Name: "迎春小玉 · 10 灵石", Jades: 10, PriceCNY: 100, CombatBonus: 0},
	{ID: "topup_6", Name: "青玉小囊 · 60 灵石", Jades: 60, PriceCNY: 600, CombatBonus: 0},
	{ID: "topup_12", Name: "招财玉匣 · 120 灵石", Jades: 120, PriceCNY: 1200, CombatBonus: 0},
	{ID: "topup_18", Name: "游历玉牒 · 180 灵石", Jades: 180, PriceCNY: 1800, CombatBonus: 0},
	{ID: "topup_30", Name: "满城灯火玉 · 300 灵石", Jades: 300, PriceCNY: 3000, CombatBonus: 0},
	{ID: "topup_48", Name: "留灯典藏玉 · 480 灵石", Jades: 480, PriceCNY: 4800, CombatBonus: 0},
	{ID: "topup_78", Name: "季享典藏玉 · 780 灵石", Jades: 780, PriceCNY: 7800, CombatBonus: 0},
}

var CelebrationTierCatalog = []CelebrationTierDef{
	{
		ItemID: "firework_cracker", Name: "迎春小爆竹 (¥1破冰)", PriceJades: 10, DurationSeconds: 45,
		FortunePoints: 10, VisualBuffID: "buff_mini_fu", VisualBuffName: "头顶「小福字」", VisualBuffSecs: 900, Kind: "cracker",
	},
	{
		ItemID: "firework_lion_dance", Name: "祥狮献瑞 (¥6整活)", PriceJades: 60, DurationSeconds: 150,
		FortunePoints: 60, VisualBuffID: "buff_lion_hat", VisualBuffName: "Q版「小醒狮头饰」", VisualBuffSecs: 900, Kind: "lion_dance",
	},
	{
		ItemID: "firework_grand_sky", Name: "满城烟火 · 天官赐福 (¥30排面)", PriceJades: 300, DurationSeconds: 240,
		FortunePoints: 300, VisualBuffID: "buff_fortune_halo", VisualBuffName: "「金红福星光环」", VisualBuffSecs: 1200, Kind: "grand_sky",
	},
}

// BlessingTemplates strictly whitelist 8 festive phrases (0 free-text UGC risk, borrowed from xuanming 2026-12-08).
var BlessingTemplates = []string{
	"", // 0 = auto default by tier
	"恭贺新春，万事胜意！",
	"金狮献瑞，招财进宝！",
	"万家灯火，天官赐福！",
	"葫云灯明，道途顺遂！",
	"今朝同欢，捷报频传！",
	"以茶会友，岁岁常安！",
	"开黑同心，旗开得胜！",
	"福星高照，喜乐长安！",
}

// FortuneMilestones deterministically unlock permanent pure cosmetics from cumulative never-resetting FortunePoints.
var FortuneMilestones = []FortuneMilestoneDef{
	{Points: 10, RewardItemID: "emote_fortune_bubble", RewardName: "迎春福气气泡", SlotLabel: "聊天气泡"},
	{Points: 100, RewardItemID: "card_frame_lion_dance", RewardName: "祥狮贺岁约战帖", SlotLabel: "约战卡底纹"},
	{Points: 300, RewardItemID: "sigil_lantern_fest", RewardName: "万家灯火·脚底阵纹", SlotLabel: "脚底阵纹"},
}

var SpiritChronicleCatalog = []SpiritChronicleEntry{
	{
		SpiritID: "char_001", Title: "葫小满 · 青葫问剑童", Origin: "葫云观后院茶灶旁",
		Personality: "嘴快心热、爱帮街坊拎米扛柴，唯独记不清别人欠自己多少茶钱。",
		Story:       "小满腰间那只青玉葫芦其实装的是井水不是烈酒。他说剑修出门最怕口渴，渴了喊招都不响亮。每次跟队友闯秘境，他总抢着先破墨沼魁的盾，生怕慢半步让桃枝和铃溪挨打。",
		Anecdote:    "【观内轶事】砚山嫌他出剑太急总溅湿宣纸，结果有回墨沼魁蓄力砸台，小满横剑一挡，回头还笑嘻嘻问砚山：这回没弄脏你新研的墨吧？",
		VoiceLines:  []string{"水带足了，剑也磨亮了，走起！", "破绽我来开，后面交给你们！", "赢啦！放挂小爆竹沾沾喜气！"},
		SkinID:      "skin_caishen_xiaoman",
	},
	{
		SpiritID: "char_002", Title: "桃枝 · 桃溪织风客", Origin: "桃溪桥畔竹编铺",
		Personality: "灵动爱吐槽、眼里揉不得慢吞吞，其实是全队最会照顾残血队友的急先锋。",
		Story:       "桃枝能听风辨出三里外的妖气，手里的桃木枝挥起来漫天花雨，专门给全队铺破绽、清减益。她嘴上总嫌小满冲太快，行动条一拉却永远跟在他身侧半步。",
		Anecdote:    "【观内轶事】她把每回打赢墨沼魁的回合数都记在折扇背面，谁破了纪录就请谁喝桃溪冰酿。",
		VoiceLines:  []string{"风起桃溪，全体提速！", "减益我清干净了，尽管输出！", "几手破阵？快发张约战卡去炫耀！"},
		SkinID:      "skin_caishen_taozhi",
	},
	{
		SpiritID: "char_003", Title: "砚山 · 玄砚镇岳郎", Origin: "青篁石庭老书坊",
		Personality: "沉稳话少、强迫症式讲究阵型齐整，全队最让人安心的厚盾靠山。",
		Story:       "砚山背着一块沉甸甸的玄砚石板，平日里替观里抄经记账，上了战场往最前面一站便是巍峨山岳。只要他拍下青玉护佑和反震壁，队友就能毫无顾忌地放手连招。",
		Anecdote:    "【观内轶事】每次队友狂按「[2]求盾求奶」，砚山其实早把盾捏在手里了，只淡淡回一句：稳住，天塌下来有我顶着。",
		VoiceLines:  []string{"退我身后，玄砚镇岳。", "尽管蓄力，看谁震伤谁。", "全员零阵亡，这局记入玉简。"},
		SkinID:      "skin_caishen_yanshan",
	},
	{
		SpiritID: "char_004", Title: "铃溪 · 清铃渡厄女", Origin: "月莲池畔采露亭",
		Personality: "温柔却有倔劲，平时轻声细语，队友掉血过半时摇铃比谁都果断。",
		Story:       "铃溪腕间的清铃能引月莲甘露，不仅能把全队从悬崖边拉回来，还能在危急关头赐下【生生不息印】硬扛致命一击。她说最好的修道不是独善其身，是让同行的人都能平平安安回家吃年夜饭。",
		Anecdote:    "【观内轶事】小满老说自己有免死印就不躲大招，铃溪笑着把他葫芦里的井水悄悄换成了微苦的清心莲子茶。",
		VoiceLines:  []string{"清铃净厄，安心向前吧。", "生生不息印已落，别怕！", "大家都在，这一局就不算难。"},
		SkinID:      "skin_caishen_lingxi",
	},
}

var FairShopCatalog = []ShopItem{
	// === PC / Console Buy-Once DLCs (Host owns -> friends co-op free! 100% real currency, 0 P2W) ===
	{
		ID: "dlc_spring_realm", Name: "新春招财秘境扩展包 (DLC)", Category: "dlc", Tier: "pc_console_dlc",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/reward_chest.png",
		Description: "PC/主机买断扩展包：解锁新春主题房主秘境与典藏外观，房主一人拥有即可免费带 4 位好友同游，零数值加成。",
	},
	{
		ID: "dlc_supporter_pack", Name: "留灯创始支持者典藏包 (DLC)", Category: "dlc", Tier: "pc_console_dlc",
		Currency: "jades", PriceCoins: 0, PriceJades: 480, PriceCNY: 4800, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/reward_chest.png",
		Description: "Steam/海外典藏支持者包：一次性解锁元宵灯会共享道场 + 五行金纹阵纹 + 招财金箔约战帖 + 金玉招财飘字 + 开黑整活语录包（0 战斗数值）。",
	},
	{
		ID: "dlc_artbook_ost", Name: "道家Q版电子设定集与原声 (DLC)", Category: "dlc", Tier: "pc_console_dlc",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/item_scroll.png",
		Description: "局外原声音乐与 4 仙灵设定画册，支持独立开发团队，0 战斗数值加成。",
	},

	// === MiniGame / Web Permanent Ad-Free Pass (100% real currency, 0 P2W) ===
	{
		ID: "card_permanent_ad_free", Name: "永久免广告特权卡", Category: "ad_free_card", Tier: "minigame_web",
		Currency: "jades", PriceCoins: 0, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/item-contract-256.png",
		Description: "小游戏与网页端一次性买断：永久跳过所有自愿激励视频（奇遇重随/乾坤倒转回溯/试穿续期/观影礼），0 战斗数值。",
	},

	// === Never-Expiring 4-Volume Pass Bookshelf (real currency unlock, play-first-pay-later, 0 P2W) ===
	{
		ID: "pass_spring_journey", Name: "新春游历通行证（永不过期）", Category: "pass", Tier: "never_expire_pass",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_round.png",
		Description: "先玩后买、永久有效、绝不赛季清零逼肝，解锁即领 1~4 档纯外观与游历币，满级溢出可追忆兑换。",
	},
	{
		ID: "pass_peach_rain", Name: "桃溪青雨手记（永不过期）", Category: "pass", Tier: "never_expire_pass",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/item_scroll.png",
		Description: "永不绝版手记书架第 2 册：零冷却切换在研，解锁青玉阵纹与纯外观游历币。",
	},
	{
		ID: "pass_moon_lotus", Name: "月莲清暑手记（永不过期）", Category: "pass", Tier: "never_expire_pass",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_square.png",
		Description: "永不绝版手记书架第 3 册：零冷却切换在研，解锁招财约战卡底纹与游历币。",
	},
	{
		ID: "pass_cloud_autumn", Name: "云峰问道手记（永不过期）", Category: "pass", Tier: "never_expire_pass",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/reward_chest.png",
		Description: "永不绝版手记书架第 4 册：零冷却切换在研，解锁五行金纹脚底阵纹与游历币。",
	},

	// === 0-Value Auspicious Companion Pets (Free default pet_cloud_gourd for 100% fairness; paid pets are pure visual companions!) ===
	{
		ID: "pet_cloud_gourd", Name: "青云小葫童（全员免费祥瑞灵宠）", Category: "companion_pet", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 0, PriceJades: 0, PriceCNY: 0, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/commerce/pet_cloud_gourd.png",
		Description: "全员免费赠送的默认伴行灵宠，确保玩法 100% 公平，同屏跟跑欢呼（0 战斗数值）。",
	},
	{
		ID: "pet_golden_toad", Name: "三足招财金蟾（祥瑞伴行灵宠）", Category: "companion_pet", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/commerce/pet_golden_toad.png",
		Description: "同屏跟跑、合击欢呼、房间与战绩卡同框展示的招财金蟾纯外观灵宠（0 战斗数值）。",
	},
	{
		ID: "pet_lucky_pixiu", Name: "瑞玉纳福貔貅（祥瑞伴行灵宠）", Category: "companion_pet", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/commerce/pet_lucky_pixiu.png",
		Description: "玉润祥云貔貅同屏伴行、开黑战绩卡专属同框（0 战斗数值，支持 1 局免费试带）。",
	},
	{
		ID: "pet_crimson_koi", Name: "锦鲤祥云小仙（祥瑞伴行灵宠）", Category: "companion_pet", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/commerce/pet_crimson_koi.png",
		Description: "红金锦鲤乘云伴行，胜利结算跃水欢呼（0 战斗数值，可赠好友）。",
	},
	{
		ID: "pet_mini_lion", Name: "新春醒狮小团子（祥瑞伴行灵宠）", Category: "companion_pet", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 180, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/commerce/pet_mini_lion.png",
		Description: "Q 版红金醒狮小团子同屏跟跑助威，绝无数值加成（0 战斗数值）。",
	},
	{
		ID: "drop_gold_ingot", Name: "金元宝铜钱·局内掉落皮肤", Category: "drop_skin", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/commerce/drop_gold_ingot.png",
		Description: "¥6 低门槛破冰纯外观：将局内灵粹/奇珍掉落替换为叮当作响的金元宝与铜钱特效（0 战斗数值）。",
	},

	// === V4 Dual-Zero 3-Tier Room Celebration Packs (0 probability + 0 coin minting, FortunePoints -> permanent cosmetics!) ===
	{
		ID: "firework_cracker", Name: "迎春小爆竹（¥1破冰）", Category: "celebration_firework", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 10, PriceCNY: 100, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/commerce/firework_cracker.png",
		Description: "双零原则（0概率/0发币）：开黑房燃放 45 秒喜庆爆竹，队友抱拳得「小福字」头饰，施放者永久 +10 福气（首发即解春节气泡）。",
	},
	{
		ID: "firework_lion_dance", Name: "祥狮献瑞（¥6醒狮）", Category: "celebration_firework", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/item-coin-256.png",
		Description: "双零原则：开黑房触发 150 秒 Q 版醒狮巡游与锣鼓演出，队友摸狮头套「小醒狮头饰」，施放者永久 +60 福气。",
	},
	{
		ID: "firework_grand_sky", Name: "满城烟火 · 天官赐福（¥30排面）", Category: "celebration_firework", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 300, PriceCNY: 3000, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/item-coin-256.png",
		Description: "双零原则：全房 240 秒多层礼花与顶部走马灯留名，队友获「金红福星光环」，施放者直接累计 +300 福气解锁全部福气外观。",
	},

	// === V4 Permanent Buy-Once Convenience Slots (Time-Preservation: never monthly rent, never locks!) ===
	{
		ID: "loadout_slot_perm", Name: "永久流派构筑预设槽（+1席）", Category: "loadout_slot", Tier: "convenience_perm",
		Currency: "jades", PriceCoins: 0, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/batch02/item_scroll.png",
		Description: "免费自带 2 套构筑预设；第 3~6 套单套 ¥6 永久买断，永不过期、永不锁槽，一键切换五行周与试炼誓约套路（0 战力）。",
	},
	{
		ID: "replay_fav_slot", Name: "精彩开黑战报永久珍藏位（+10格）", Category: "replay_slot", Tier: "convenience_perm",
		Currency: "jades", PriceCoins: 0, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/item-contract-256.png",
		Description: "免费永久珍藏 5 场精彩开黑战报；¥6 永久扩容 +10 格（最高 25 格），锁存高光破阵纪录（0 战力）。",
	},

	// === Four-Spirit Spring Skins (1 classic coin/jade + 3 new spirit skins for Complete-the-Set!) ===
	{
		ID: "skin_caishen_xiaoman", Name: "葫小满·招财进宝新春衣", Category: "skin", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 120, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_robe.png",
		Description: "道家 Q 版新春招财纯外观皮肤（明码直购、零抽卡、0 战斗数值加成）。",
	},
	{
		ID: "skin_caishen_taozhi", Name: "桃枝·桃花迎春贺岁衣", Category: "skin", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_fan.png",
		Description: "桃枝专属新春迎福纯外观皮肤，集齐四仙灵合篇可享缺口 8.5 折（0 战斗数值）。",
	},
	{
		ID: "skin_caishen_yanshan", Name: "砚山·金砚纳福镇岳袍", Category: "skin", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_robe.png",
		Description: "砚山专属金砚纳福道袍纯外观，厚重祥云织金边（0 战斗数值）。",
	},
	{
		ID: "skin_caishen_lingxi", Name: "铃溪·月莲岁安祈福裳", Category: "skin", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_bell.png",
		Description: "铃溪专属新春月莲祈福纯外观，步步清铃伴岁安（0 战斗数值）。",
	},

	// === High-ROI Team-Shared Room Themes (1 owner -> all 5 teammates share visually!) ===
	{
		ID: "room_spring_fortune", Name: "春节招财道场主题", Category: "room_theme", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 160, PriceJades: 160, PriceCNY: 1600, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/item-coin-256.png",
		Description: "开黑房内只要任一队友拥有，全队共享红灯笼、春联与聚宝盆节庆视觉氛围（0 数值加成）。",
	},
	{
		ID: "room_lantern_fest", Name: "元宵灯会·共享道场主题", Category: "room_theme", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 160, PriceCNY: 1600, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_bell.png",
		Description: "高曝光全队共享道场主题：满庭花灯与暖金飘絮，一人拥有五人同享（0 战斗数值）。",
	},
	{
		ID: "room_peach_spring", Name: "桃溪踏青·共享道场主题", Category: "room_theme", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 160, PriceCNY: 1600, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_fan.png",
		Description: "全队共享春日落英与纸鸢清风视觉氛围（0 战斗数值）。",
	},
	{
		ID: "room_moon_midautumn", Name: "月莲中秋·共享道场主题", Category: "room_theme", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 160, PriceCNY: 1600, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_square.png",
		Description: "全队共享澄明玉兔月莲池影视觉氛围（0 战斗数值）。",
	},

	// === High-Exposure Lightweight Cosmetics (Damage Popups, Co-op Signals, Resonance FX, Sigils, Card Skins) ===
	{
		ID: "vfx_dmg_gold_jade", Name: "金玉招财·暴击飘字皮肤", Category: "damage_skin", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/item-coin-256.png",
		Description: "每局高频曝光：伤害、暴击与破绽引爆数字呈现金玉祥云招财样式（0 战斗数值）。",
	},
	{
		ID: "vfx_dmg_peach_ink", Name: "桃墨飞花·暴击飘字皮肤", Category: "damage_skin", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_fan.png",
		Description: "战斗飘字化作水墨桃瓣飞花风格，全队同步观赏（0 战斗数值）。",
	},
	{
		ID: "emote_coop_banter", Name: "开黑整活语录贴纸包", Category: "emote_pack", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/launch-art/assets/b06_ui_badge_online/badge-online.png",
		Description: "为 4 格联机快捷信号解锁「救救孩子！/别急我开大！/这把必赢/财神到」整活气泡（0 战斗数值）。",
	},
	{
		ID: "resonance_spring_lantern", Name: "新春花灯共鸣特效", Category: "resonance_fx", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 140, PriceJades: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_bell.png",
		Description: "释放全队乾坤共鸣时全员可见新春花灯祥云特效（纯视觉表现，0 数值）。",
	},
	{
		ID: "banner_jade_gourd", Name: "青玉葫芦入场战旗", Category: "banner", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 80, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/item_scroll.png",
		Description: "开局展示专属青玉葫芦祥云战旗（纯外观，0 数值）。",
	},
	{
		ID: "mvp_golden_toad", Name: "金蟾纳福结算 MVP 动作", Category: "mvp_pose", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 90, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_fan.png",
		Description: "获得联机 MVP 时触发三足金蟾招财贺岁结算演出（纯外观，0 数值）。",
	},
	{
		ID: "frame_spring_knot", Name: "盘长中国结头像框", Category: "avatar_frame", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 60, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/launch-art/assets/avatar_frames/avatar-frame-selected.png",
		Description: "新春盘长结饰头像框（纯装饰，0 数值）。",
	},
	{
		ID: "emote_spring_pack", Name: "新春贺岁联机表情包", Category: "emote_pack", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 60, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/launch-art/assets/b06_ui_badge_online/badge-online.png",
		Description: "为 4 格联机快捷信号解锁招财进宝/岁岁平安贺岁气泡（纯视觉，0 数值）。",
	},
	{
		ID: "sigil_wuxing_gold", Name: "五行金纹·脚底阵纹", Category: "formation_sigil", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 90, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_round.png",
		Description: "战斗全场脚底浮现金色五行道纹，全队与观战清晰可见（0 战斗数值）。",
	},
	{
		ID: "sigil_lotus_jade", Name: "月莲青玉·脚底阵纹", Category: "formation_sigil", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 90, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_square.png",
		Description: "战斗全场脚底浮现清凉月莲青玉阵纹（0 战斗数值）。",
	},
	{
		ID: "card_frame_fortune", Name: "招财金箔·约战卡底纹", Category: "share_card_skin", Tier: "cosmetic",
		Currency: "coins", PriceCoins: 70, PriceJades: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/item-contract-256.png",
		Description: "签发试炼誓约战绩约战卡时展示招财金箔祥云底纹（0 战斗数值）。",
	},

	// === Fortune Milestone Exclusive Pure Cosmetics (auto-unlocked by permanent FortunePoints, never sold separately) ===
	{
		ID: "emote_fortune_bubble", Name: "迎春福气气泡（福气里程碑）", Category: "emote_pack", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 9999, PriceCNY: 0, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/launch-art/assets/b06_ui_badge_online/badge-online.png",
		Description: "累计 10 福气（首放 ¥1 爆竹即得）自动解锁的永久红金年味联机气泡（0 数值）。",
	},
	{
		ID: "card_frame_lion_dance", Name: "祥狮贺岁约战帖（福气里程碑）", Category: "share_card_skin", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 9999, PriceCNY: 0, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/item-contract-256.png",
		Description: "累计 100 福气自动解锁的红金醒狮约战分享卡底纹（0 数值）。",
	},
	{
		ID: "sigil_lantern_fest", Name: "万家灯火·脚底阵纹（福气里程碑）", Category: "formation_sigil", Tier: "cosmetic",
		Currency: "jades", PriceCoins: 0, PriceJades: 9999, PriceCNY: 0, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/batch02/sigil_round.png",
		Description: "累计 300 福气自动解锁的万家灯火红金祥云阵纹（0 数值）。",
	},
}

var NeverExpirePassTiers = []PassTier{
	{Tier: 1, RequiredXP: 100, RewardItemID: "frame_spring_knot", RewardName: "盘长中国结头像框", RewardCoins: 40, CombatBonus: 0},
	{Tier: 2, RequiredXP: 250, RewardItemID: "emote_spring_pack", RewardName: "新春贺岁联机表情包", RewardCoins: 50, CombatBonus: 0},
	{Tier: 3, RequiredXP: 450, RewardItemID: "banner_jade_gourd", RewardName: "青玉葫芦入场战旗", RewardCoins: 60, CombatBonus: 0},
	{Tier: 4, RequiredXP: 700, RewardItemID: "mvp_golden_toad", RewardName: "金蟾纳福结算 MVP 动作", RewardCoins: 100, CombatBonus: 0},
}

// PassBookshelfCatalog provides 4 never-expiring travel pass volumes (real-currency unlock, never self-funding).
var PassBookshelfCatalog = []PassVolumeDef{
	{
		ID: "pass_spring_journey", Name: "第 1 册 · 新春招财游历录", PriceJades: 180, PriceCoins: 0, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "先玩后买·永不过期（¥18）：含中国结头像框、新春表情包、青玉战旗与金蟾 MVP 动作。",
		Tiers:       NeverExpirePassTiers,
	},
	{
		ID: "pass_peach_rain", Name: "第 2 册 · 桃溪青雨游历录", PriceJades: 180, PriceCoins: 0, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "先玩后买·永不过期（¥18）：解锁月莲青玉脚底阵纹与 260 游历外观币，随时切换在研。",
		Tiers: []PassTier{
			{Tier: 1, RequiredXP: 100, RewardName: "桃溪迎风外显币礼", RewardCoins: 50, CombatBonus: 0},
			{Tier: 2, RequiredXP: 250, RewardItemID: "sigil_lotus_jade", RewardName: "月莲青玉·脚底阵纹", RewardCoins: 50, CombatBonus: 0},
			{Tier: 3, RequiredXP: 450, RewardName: "青雨游历外观币礼", RewardCoins: 60, CombatBonus: 0},
			{Tier: 4, RequiredXP: 700, RewardName: "桃溪典藏回馈币礼", RewardCoins: 100, CombatBonus: 0},
		},
	},
	{
		ID: "pass_moon_lotus", Name: "第 3 册 · 月莲清暑游历录", PriceJades: 180, PriceCoins: 0, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "先玩后买·永不过期（¥18）：解锁招财金箔约战卡底纹与 260 游历外观币。",
		Tiers: []PassTier{
			{Tier: 1, RequiredXP: 100, RewardName: "月莲清风外观币礼", RewardCoins: 50, CombatBonus: 0},
			{Tier: 2, RequiredXP: 250, RewardItemID: "card_frame_fortune", RewardName: "招财金箔·约战卡底纹", RewardCoins: 50, CombatBonus: 0},
			{Tier: 3, RequiredXP: 450, RewardName: "夏夜流萤外观币礼", RewardCoins: 60, CombatBonus: 0},
			{Tier: 4, RequiredXP: 700, RewardName: "月莲典藏回馈币礼", RewardCoins: 100, CombatBonus: 0},
		},
	},
	{
		ID: "pass_cloud_autumn", Name: "第 4 册 · 云峰问道游历录", PriceJades: 180, PriceCoins: 0, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "先玩后买·永不过期（¥18）：解锁五行金纹脚底阵纹与 260 游历外观币。",
		Tiers: []PassTier{
			{Tier: 1, RequiredXP: 100, RewardName: "云峰初览外观币礼", RewardCoins: 50, CombatBonus: 0},
			{Tier: 2, RequiredXP: 250, RewardItemID: "sigil_wuxing_gold", RewardName: "五行金纹·脚底阵纹", RewardCoins: 50, CombatBonus: 0},
			{Tier: 3, RequiredXP: 450, RewardName: "金秋问道外观币礼", RewardCoins: 60, CombatBonus: 0},
			{Tier: 4, RequiredXP: 700, RewardName: "云峰典藏回馈币礼", RewardCoins: 100, CombatBonus: 0},
		},
	},
}

// CosmeticBundleCatalog provides Steam-style Complete-the-Set 8.5x (15% off) bundles charging ONLY for missing items.
var CosmeticBundleCatalog = []CosmeticBundleDef{
	{
		ID: "bundle_spring_collection", Name: "新春招财典藏补齐包（缺口8.5折）", Currency: "coins",
		ItemIDs:     []string{"skin_caishen_xiaoman", "room_spring_fortune", "resonance_spring_lantern", "banner_jade_gourd", "mvp_golden_toad", "frame_spring_knot", "emote_spring_pack"},
		DiscountBps: 8500, CombatBonus: 0,
		Description: "Steam 式智能补齐：只按尚未拥有的件数计算 8.5 折，绝不重复收费（0 数值）。",
	},
	{
		ID: "bundle_battle_showcase", Name: "开黑排面三件套补齐包（缺口8.5折）", Currency: "coins",
		ItemIDs:     []string{"sigil_wuxing_gold", "sigil_lotus_jade", "card_frame_fortune"},
		DiscountBps: 8500, CombatBonus: 0,
		Description: "脚底阵纹 + 约战卡底纹全队高频曝光组合，按缺失项自动 8.5 折（0 数值）。",
	},
	{
		ID: "bundle_four_spirits_spring", Name: "四仙灵新春合篇补齐包（缺口8.5折）", Currency: "jades",
		ItemIDs:     []string{"skin_caishen_xiaoman", "skin_caishen_taozhi", "skin_caishen_yanshan", "skin_caishen_lingxi"},
		DiscountBps: 8500, CombatBonus: 0,
		Description: "葫小满/桃枝/砚山/铃溪四仙灵新春合篇：只按缺失件数 8.5 折灵石补齐（0 数值）。",
	},
	{
		ID: "bundle_four_seasons_dojos", Name: "四季共享道场合集补齐包（缺口8.5折）", Currency: "jades",
		ItemIDs:     []string{"room_spring_fortune", "room_lantern_fest", "room_peach_spring", "room_moon_midautumn"},
		DiscountBps: 8500, CombatBonus: 0,
		Description: "一人拥有五人同享的四季道场主题合集，按缺失项 8.5 折补齐（0 数值）。",
	},
	{
		ID: "bundle_auspicious_pets", Name: "新春祥瑞灵宠伴行礼盒（缺口8.5折）", Currency: "jades",
		ItemIDs:     []string{"pet_golden_toad", "pet_lucky_pixiu", "pet_crimson_koi", "pet_mini_lion"},
		DiscountBps: 8500, CombatBonus: 0,
		Description: "金蟾/貔貅/锦鲤/醒狮四祥瑞纯外观灵宠：自动扣减已拥有单品，缺口部分享 8.5 折（0 战斗数值）。",
	},
}

// FestivalBoxCatalog provides deterministic CHOOSE_ONE cosmetic gift boxes (zero gacha randomness).
var FestivalBoxCatalog = []FestivalBoxDef{
	{
		ID: "fest_spring_choose_one", Name: "新春纯外观四选一自选匣",
		GrantMode: "CHOOSE_ONE", PriceCoins: 85, OriginalPriceCoins: 120,
		OptionItemIDs: []string{"skin_caishen_xiaoman", "sigil_wuxing_gold", "sigil_lotus_jade", "card_frame_fortune"},
		StartUnix:     0, EndUnix: 0, CombatBonus: 0,
		Description: "拒绝随机抽卡！直接自选 4 款纯外观之一立即入库，绝无凑数废品（0 战斗数值）。",
	},
}

var VowCatalog = []VowMeta{
	{Bit: 0, Mask: 1, ID: "vow_no_heal", Name: "断泉硬抗", Description: "禁用友方技能治疗（护盾与免死印仍生效）"},
	{Bit: 1, Mask: 2, ID: "vow_no_resonance", Name: "绝鸣孤勇", Description: "禁用全队乾坤共鸣，纯靠技能连携破阵"},
	{Bit: 2, Mask: 4, ID: "vow_iron_boss", Name: "玄甲魁首", Description: "首领墨沼魁开场额外获 20% 护盾且更频繁蓄力"},
	{Bit: 3, Mask: 8, ID: "vow_tight_pace", Name: "疾风限刻", Description: "敌方行动条推进 +15%，拒绝拖延磨血"},
}

const (
	PassMaxTier              = 4
	PassFinalTierRequiredXP  = 700
	PassOverflowStepXP       = 200
	PassOverflowRewardCoins  = 60
)

var AchievementCatalog = []AchievementDef{
	{ID: "first_coop_win", Name: "葫门初捷", Description: "完成首次联机或单人秘境告捷", RewardCoins: 60},
	{ID: "spring_shared_party", Name: "招财同欢", Description: "在共享新春招财主题房间完成一次联机秘境", RewardCoins: 80},
	{ID: "boss_mozhao_slayer", Name: "镇伏墨沼魁", Description: "击败首领墨沼魁", RewardCoins: 80},
	{ID: "endless_survivor", Name: "无尽问道", Description: "在无尽试炼模式通关至少 3 波并成功撤离或告捷", RewardCoins: 100},
	{ID: "no_down_clear", Name: "金身不破", Description: "全员零阵亡完成秘境", RewardCoins: 80},
	{ID: "vow_challenger_clear", Name: "誓约破阵", Description: "勾选至少 1 条自选试炼誓约并成功告捷", RewardCoins: 80},
	{ID: "vow_record_breaker", Name: "破友纪录", Description: "接受好友约战卡并以更少行动手数打破原纪录", RewardCoins: 100},
}

const (
	WeeklyRewardedAdCap      = 14 // UTC+8 Monday 05:00 weekly cap (anti-chore: zero daily reset!)
	WeeklyTrialAdCap         = 7  // Weekly cap for ad-renewed 1h cosmetic trials
	TrialDurationSeconds     = 3600
	CelebrationRewardCoins   = 0  // V4 Dual-Zero invariant: 0 probability + 0 economic coin minting!
	MaxChallengeCardsPerUser = 10
	FreeLoadoutSlots         = 2  // 2 permanent free loadout preset slots
	MaxExtraLoadoutSlots     = 4  // Up to 6 total via buy-once 60 jades/slot (never monthly rent!)
	LoadoutSlotPriceJades    = 60
	FreeFavoriteReplays      = 5  // 5 permanent free favorite battle highlights
	ReplayExpandStep         = 10 // +10 permanent favorite replay slots per purchase
	MaxReplayExpansions      = 2  // Up to 25 total favorite highlights
	ReplaySlotPriceJades     = 60
	MaxSpiritLevel           = 20
)

// ValidateFairCatalog enforces zero Pay-to-Win, zero gacha, never-expiring passes, and dual-currency isolation.
func ValidateFairCatalog(items []ShopItem) error {
	for _, it := range items {
		if it.CombatBonus != 0 {
			return fmt.Errorf("fair monetization violation: item %s has combatBonus=%d (must be 0)", it.ID, it.CombatBonus)
		}
		if it.IsGacha {
			return fmt.Errorf("fair monetization violation: item %s has isGacha=true (forbidden)", it.ID)
		}
		if it.Category == "pass" && (it.SeasonReset || !it.NeverExpires) {
			return fmt.Errorf("fair monetization violation: pass %s must never expire and never season-reset", it.ID)
		}
		// Dual-currency physical isolation: premium passes, ad-free card, DLCs, dual-zero fireworks, and permanent slots MUST require real jades!
		switch it.Category {
		case "pass", "ad_free_card", "dlc", "celebration_firework", "loadout_slot", "replay_slot":
			if it.Currency != "jades" || it.PriceJades <= 0 || it.PriceCoins != 0 {
				return fmt.Errorf("dual-currency isolation violation: %s (%s) must require real SpiritJades (PriceCoins==0)", it.ID, it.Category)
			}
		}
	}
	for _, vol := range PassBookshelfCatalog {
		if vol.CombatBonus != 0 || vol.SeasonReset || !vol.NeverExpires || vol.PriceJades <= 0 || vol.PriceCoins != 0 {
			return fmt.Errorf("fair monetization violation: pass volume %s violates never-expire/zero-P2W/dual-currency", vol.ID)
		}
		for _, pt := range vol.Tiers {
			if pt.CombatBonus != 0 {
				return fmt.Errorf("fair monetization violation: pass %s tier %d has combatBonus=%d", vol.ID, pt.Tier, pt.CombatBonus)
			}
		}
	}
	for _, b := range CosmeticBundleCatalog {
		if b.CombatBonus != 0 || b.DiscountBps <= 0 || b.DiscountBps >= 10000 {
			return fmt.Errorf("fair monetization violation: bundle %s invalid", b.ID)
		}
	}
	for _, fb := range FestivalBoxCatalog {
		if fb.CombatBonus != 0 || fb.GrantMode != "CHOOSE_ONE" || len(fb.OptionItemIDs) < 2 {
			return fmt.Errorf("fair monetization violation: festival box %s must be deterministic CHOOSE_ONE with 0 combatBonus", fb.ID)
		}
	}
	return ValidateLightPrivilegeCatalog(LightPrivilegeCatalog)
}

// ValidateLightPrivilegeCatalog guarantees zero-P2W and zero-daily-checkin invariants on privilege plans.
func ValidateLightPrivilegeCatalog(plans []LightPrivilegePlan) error {
	for _, lp := range plans {
		if lp.CombatBonus != 0 || lp.DailyCheckin || lp.Days <= 0 || lp.PriceJades <= 0 {
			return fmt.Errorf("fair monetization violation: light privilege %s violates zero-P2W/zero-daily-checkin", lp.PlanID)
		}
	}
	return nil
}

func FindJadeTopupPack(id string) (JadeTopupPack, bool) {
	for _, p := range JadeTopupCatalog {
		if p.ID == id {
			return p, true
		}
	}
	return JadeTopupPack{}, false
}

func FindCelebrationTier(itemID string) (CelebrationTierDef, bool) {
	if itemID == "" || itemID == "party_firework_pack" {
		return CelebrationTierCatalog[0], true // graceful legacy alias -> ¥1 cracker
	}
	for _, c := range CelebrationTierCatalog {
		if c.ItemID == itemID {
			return c, true
		}
	}
	return CelebrationTierDef{}, false
}

func CurrentWeekKey(now time.Time) int {
	cst := time.FixedZone("UTC+8", 8*3600)
	anchor := time.Date(2026, 1, 5, 5, 0, 0, 0, cst)
	localNow := now.In(cst)
	weeks := int(localNow.Sub(anchor) / (7 * 24 * time.Hour))
	if localNow.Before(anchor) {
		weeks--
	}
	return 202600 + weeks
}

func FindPassVolume(id string) (PassVolumeDef, bool) {
	for _, v := range PassBookshelfCatalog {
		if v.ID == id {
			return v, true
		}
	}
	return PassVolumeDef{}, false
}

func FindCosmeticBundle(id string) (CosmeticBundleDef, bool) {
	for _, b := range CosmeticBundleCatalog {
		if b.ID == id {
			return b, true
		}
	}
	return CosmeticBundleDef{}, false
}

func FindFestivalBox(id string) (FestivalBoxDef, bool) {
	for _, f := range FestivalBoxCatalog {
		if f.ID == id {
			return f, true
		}
	}
	return FestivalBoxDef{}, false
}

func IsTrialEligibleCategory(cat string) bool {
	switch cat {
	case "skin", "companion_pet", "drop_skin", "room_theme", "resonance_fx", "damage_skin", "formation_sigil", "share_card_skin", "banner", "mvp_pose", "avatar_frame", "emote_pack":
		return true
	default:
		return false
	}
}

func CurrentWeeklyWuXing(now time.Time) WeeklyWuXingMeta {
	cst := time.FixedZone("UTC+8", 8*3600)
	anchor := time.Date(2026, 1, 5, 5, 0, 0, 0, cst)
	localNow := now.In(cst)
	weeks := int(localNow.Sub(anchor) / (7 * 24 * time.Hour))
	if localNow.Before(anchor) {
		weeks--
	}
	idx := ((weeks % len(WeeklyWuXingSchedule)) + len(WeeklyWuXingSchedule)) % len(WeeklyWuXingSchedule)
	return WeeklyWuXingSchedule[idx]
}

func CurrentSeasonalTheme(now time.Time) SeasonalThemeMeta {
	cst := time.FixedZone("UTC+8", 8*3600)
	anchor := time.Date(2026, 1, 5, 5, 0, 0, 0, cst)
	localNow := now.In(cst)
	// Auto-cycle 4 free seasonal themes every 4 weeks with zero FOMO
	seasons := int(localNow.Sub(anchor) / (28 * 24 * time.Hour))
	if localNow.Before(anchor) {
		seasons--
	}
	idx := ((seasons % len(AutoCycleSeasonalThemes)) + len(AutoCycleSeasonalThemes)) % len(AutoCycleSeasonalThemes)
	return AutoCycleSeasonalThemes[idx]
}

func FindSpiritMeta(id string) SpiritMeta {
	for _, s := range LaunchSpirits {
		if s.ID == id {
			return s
		}
	}
	return LaunchSpirits[0]
}

func FindOpeningMeta(id string) (OpeningSkillMeta, bool) {
	for _, o := range FreeOpeningCatalog {
		if o.ID == id {
			return o, true
		}
	}
	return OpeningSkillMeta{}, false
}

func FindPassiveMeta(id string) (PassiveSkillMeta, bool) {
	for _, p := range FreePassiveCatalog {
		if p.ID == id {
			return p, true
		}
	}
	return PassiveSkillMeta{}, false
}

func FindFormationMeta(id string) FormationMeta {
	for _, f := range FreeFormationCatalog {
		if f.ID == id {
			return f
		}
	}
	return FreeFormationCatalog[0]
}

// ValidateLoadout enforces valid opening + mutually-exclusive passive groups (100% free, zero paid slots).
func ValidateLoadout(openingID, passive1ID, passive2ID string) error {
	if _, ok := FindOpeningMeta(openingID); !ok {
		return fmt.Errorf("unknown openingSkillId %q", openingID)
	}
	p1, ok1 := FindPassiveMeta(passive1ID)
	if !ok1 {
		return fmt.Errorf("unknown passive1Id %q", passive1ID)
	}
	p2, ok2 := FindPassiveMeta(passive2ID)
	if !ok2 {
		return fmt.Errorf("unknown passive2Id %q", passive2ID)
	}
	if p1.ID == p2.ID || p1.ExclusiveGroup == p2.ExclusiveGroup {
		return fmt.Errorf("mutually exclusive passives cannot share group %q (%s & %s)", p1.ExclusiveGroup, p1.ID, p2.ID)
	}
	return nil
}

func FindShopItem(id string) (ShopItem, bool) {
	for _, it := range FairShopCatalog {
		if it.ID == id {
			return it, true
		}
	}
	return ShopItem{}, false
}

func ClassifyPlatformTier(platform string) string {
	switch platform {
	case "steam", "steam_deck", "wegame", "epic", "taptap_pc", "itch", "switch", "ps5", "xbox":
		return "pc_console"
	case "wechat_minigame", "douyin_minigame", "kuaishou_minigame", "qq_minigame",
		"bilibili_minigame", "alipay_minigame", "quickgame", "discord",
		"youtube_playables", "poki", "crazygames", "telegram", "webgl":
		return "minigame_web"
	default:
		return "mobile"
	}
}
