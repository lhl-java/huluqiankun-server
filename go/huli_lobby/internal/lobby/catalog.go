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
	Category         string `json:"category"`         // dlc, ad_free_card, skin, room_theme, resonance_fx, banner, mvp_pose, avatar_frame, emote_pack, pass
	Tier             string `json:"tier"`             // pc_console_dlc, minigame_web, cosmetic, never_expire_pass
	PriceCoins       int    `json:"priceCoins"`       // cosmetic coins earned in-game or fixed-price direct purchase
	PriceCNY         int    `json:"priceCny"`         // fen (0 means free/coin-purchasable, or fixed transparent price)
	CombatBonus      int    `json:"combatBonus"`      // HARD INVARIANT: MUST BE 0
	IsGacha          bool   `json:"isGacha"`          // HARD INVARIANT: MUST BE FALSE
	TeamSharedVisual bool   `json:"teamSharedVisual"` // True if whole party sees theme/effect
	NeverExpires     bool   `json:"neverExpires"`
	SeasonReset      bool   `json:"seasonReset"` // HARD INVARIANT: FALSE for passes
	Giftable         bool   `json:"giftable"`
	IconKey          string `json:"iconKey"`
	Description      string `json:"description"`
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
	PriceCoins   int        `json:"priceCoins"`
	NeverExpires bool       `json:"neverExpires"` // HARD INVARIANT: TRUE
	SeasonReset  bool       `json:"seasonReset"`  // HARD INVARIANT: FALSE
	CombatBonus  int        `json:"combatBonus"`  // HARD INVARIANT: 0
	Description  string     `json:"description"`
	Tiers        []PassTier `json:"tiers"`
}

type CosmeticBundleDef struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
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
		DefaultPassive2: "pas_guard_resonance",
	},
	{
		ID: "char_004", Name: "铃溪", Role: "healer",
		PortraitKey:     "delivery/characters/char_004-master-1536.png",
		Description:     "清铃灵泉急救、净莲驱散与生生不息免死回生印，稳定团队续航。",
		SkillNames:      []string{"清铃水波", "灵泉回春", "净莲祈福", "生生不息印"},
		DefaultOpening:  "open_qingxin_barrier",
		DefaultPassive1: "pas_healing_shield",
		DefaultPassive2: "pas_cleanse_haste",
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

var FairShopCatalog = []ShopItem{
	{
		ID: "dlc_spring_realm", Name: "新春招财秘境扩展包 (DLC)", Category: "dlc", Tier: "pc_console_dlc",
		PriceCoins: 0, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/reward_chest.png",
		Description: "PC/主机买断制扩展内容包：解锁新春主题房主秘境与典藏外观，房主拥有即可免费带好友同游，零数值加成。",
	},
	{
		ID: "card_permanent_ad_free", Name: "永久免广告特权卡", Category: "ad_free_card", Tier: "minigame_web",
		PriceCoins: 180, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/item-contract-256.png",
		Description: "小游戏与网页端一次性买断：永久跳过所有自愿激励视频广告，直接领取外观币与灵粹奖励。",
	},
	{
		ID: "skin_caishen_xiaoman", Name: "葫小满·招财进宝新春衣", Category: "skin", Tier: "cosmetic",
		PriceCoins: 120, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_robe.png",
		Description: "道家 Q 版新春招财纯外观皮肤（明码直购、零抽卡、0 战斗数值加成）。",
	},
	{
		ID: "room_spring_fortune", Name: "春节招财道场主题", Category: "room_theme", Tier: "cosmetic",
		PriceCoins: 160, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/item-coin-256.png",
		Description: "开黑房内只要任一队友拥有，全队共享红灯笼、春联与聚宝盆节庆视觉氛围（0 数值加成）。",
	},
	{
		ID: "resonance_spring_lantern", Name: "新春花灯共鸣特效", Category: "resonance_fx", Tier: "cosmetic",
		PriceCoins: 140, PriceCNY: 1200, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_bell.png",
		Description: "释放全队乾坤共鸣时全员可见新春花灯祥云特效（纯视觉表现，0 数值）。",
	},
	{
		ID: "banner_jade_gourd", Name: "青玉葫芦入场战旗", Category: "banner", Tier: "cosmetic",
		PriceCoins: 80, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/item_scroll.png",
		Description: "开局展示专属青玉葫芦祥云战旗（纯外观，0 数值）。",
	},
	{
		ID: "mvp_golden_toad", Name: "金蟾纳福结算 MVP 动作", Category: "mvp_pose", Tier: "cosmetic",
		PriceCoins: 90, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/equip_fan.png",
		Description: "获得联机 MVP 时触发三足金蟾招财贺岁结算演出（纯外观，0 数值）。",
	},
	{
		ID: "frame_spring_knot", Name: "盘长中国结头像框", Category: "avatar_frame", Tier: "cosmetic",
		PriceCoins: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/launch-art/assets/avatar_frames/avatar-frame-selected.png",
		Description: "新春盘长结饰头像框（纯装饰，0 数值）。",
	},
	{
		ID: "emote_spring_pack", Name: "新春贺岁联机表情包", Category: "emote_pack", Tier: "cosmetic",
		PriceCoins: 60, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/launch-art/assets/b06_ui_badge_online/badge-online.png",
		Description: "为 4 格联机快捷信号解锁招财进宝/岁岁平安贺岁气泡（纯视觉，0 数值）。",
	},
	{
		ID: "pass_spring_journey", Name: "新春游历通行证（永不过期）", Category: "pass", Tier: "never_expire_pass",
		PriceCoins: 150, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_round.png",
		Description: "购买后永久有效、绝不赛季清零逼肝，随时打几局即可逐步领满 1~4 档纯外观奖励，满级后溢出经验还可兑换往季追忆外观币。",
	},
	{
		ID: "pass_peach_rain", Name: "桃溪青雨手记（永不过期）", Category: "pass", Tier: "never_expire_pass",
		PriceCoins: 150, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/item_scroll.png",
		Description: "永不绝版手记书架第 2 册：自由切换在研，解锁青玉阵纹与外观币，绝不赛季清零。",
	},
	{
		ID: "pass_moon_lotus", Name: "月莲清暑手记（永不过期）", Category: "pass", Tier: "never_expire_pass",
		PriceCoins: 150, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_square.png",
		Description: "永不绝版手记书架第 3 册：自由切换在研，解锁招财约战卡底纹与外观币，绝不绝版。",
	},
	{
		ID: "pass_cloud_autumn", Name: "云峰问道手记（永不过期）", Category: "pass", Tier: "never_expire_pass",
		PriceCoins: 150, PriceCNY: 1800, CombatBonus: 0, IsGacha: false, NeverExpires: true, SeasonReset: false, Giftable: true,
		IconKey: "delivery/items/batch02/reward_chest.png",
		Description: "永不绝版手记书架第 4 册：自由切换在研，解锁五行金纹脚底阵纹与外观币。",
	},
	{
		ID: "sigil_wuxing_gold", Name: "五行金纹·脚底阵纹", Category: "formation_sigil", Tier: "cosmetic",
		PriceCoins: 90, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_round.png",
		Description: "战斗全场脚底浮现金色五行道纹，全队与观战清晰可见（0 战斗数值）。",
	},
	{
		ID: "sigil_lotus_jade", Name: "月莲青玉·脚底阵纹", Category: "formation_sigil", Tier: "cosmetic",
		PriceCoins: 90, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/batch02/sigil_square.png",
		Description: "战斗全场脚底浮现清凉月莲青玉阵纹（0 战斗数值）。",
	},
	{
		ID: "card_frame_fortune", Name: "招财金箔·约战卡底纹", Category: "share_card_skin", Tier: "cosmetic",
		PriceCoins: 70, PriceCNY: 600, CombatBonus: 0, IsGacha: false, NeverExpires: true, Giftable: true,
		IconKey: "delivery/items/item-contract-256.png",
		Description: "签发试炼誓约战绩约战卡时展示招财金箔祥云底纹（0 战斗数值）。",
	},
	{
		ID: "party_firework_pack", Name: "招财庆功礼炮（开黑房同乐）", Category: "celebration_firework", Tier: "cosmetic",
		PriceCoins: 30, PriceCNY: 300, CombatBonus: 0, IsGacha: false, TeamSharedVisual: true, NeverExpires: true, Giftable: false,
		IconKey: "delivery/items/item-coin-256.png",
		Description: "在 1~5 人开黑房内燃放庆功礼炮，全队触发喜庆特效并每人领取 +20 纯外观币红包（0 战力，周上限防刷）。",
	},
}

var NeverExpirePassTiers = []PassTier{
	{Tier: 1, RequiredXP: 100, RewardItemID: "frame_spring_knot", RewardName: "盘长中国结头像框", RewardCoins: 40, CombatBonus: 0},
	{Tier: 2, RequiredXP: 250, RewardItemID: "emote_spring_pack", RewardName: "新春贺岁联机表情包", RewardCoins: 50, CombatBonus: 0},
	{Tier: 3, RequiredXP: 450, RewardItemID: "banner_jade_gourd", RewardName: "青玉葫芦入场战旗", RewardCoins: 60, CombatBonus: 0},
	{Tier: 4, RequiredXP: 700, RewardItemID: "mvp_golden_toad", RewardName: "金蟾纳福结算 MVP 动作", RewardCoins: 100, CombatBonus: 0},
}

// PassBookshelfCatalog provides 4 never-expiring travel pass volumes that never vanish (zero FOMO).
var PassBookshelfCatalog = []PassVolumeDef{
	{
		ID: "pass_spring_journey", Name: "第 1 册 · 新春招财游历录", PriceCoins: 150, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "永不过期：含中国结头像框、新春表情包、青玉战旗与金蟾 MVP 动作。",
		Tiers:       NeverExpirePassTiers,
	},
	{
		ID: "pass_peach_rain", Name: "第 2 册 · 桃溪青雨游历录", PriceCoins: 150, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "永不过期：解锁月莲青玉脚底阵纹与 260 外观币，随时切换在研。",
		Tiers: []PassTier{
			{Tier: 1, RequiredXP: 100, RewardName: "桃溪迎风外显币礼", RewardCoins: 50, CombatBonus: 0},
			{Tier: 2, RequiredXP: 250, RewardItemID: "sigil_lotus_jade", RewardName: "月莲青玉·脚底阵纹", RewardCoins: 50, CombatBonus: 0},
			{Tier: 3, RequiredXP: 450, RewardName: "青雨游历外观币礼", RewardCoins: 60, CombatBonus: 0},
			{Tier: 4, RequiredXP: 700, RewardName: "桃溪典藏回馈币礼", RewardCoins: 100, CombatBonus: 0},
		},
	},
	{
		ID: "pass_moon_lotus", Name: "第 3 册 · 月莲清暑游历录", PriceCoins: 150, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "永不过期：解锁招财金箔约战卡底纹与 260 外观币。",
		Tiers: []PassTier{
			{Tier: 1, RequiredXP: 100, RewardName: "月莲清风外观币礼", RewardCoins: 50, CombatBonus: 0},
			{Tier: 2, RequiredXP: 250, RewardItemID: "card_frame_fortune", RewardName: "招财金箔·约战卡底纹", RewardCoins: 50, CombatBonus: 0},
			{Tier: 3, RequiredXP: 450, RewardName: "夏夜流萤外观币礼", RewardCoins: 60, CombatBonus: 0},
			{Tier: 4, RequiredXP: 700, RewardName: "月莲典藏回馈币礼", RewardCoins: 100, CombatBonus: 0},
		},
	},
	{
		ID: "pass_cloud_autumn", Name: "第 4 册 · 云峰问道游历录", PriceCoins: 150, NeverExpires: true, SeasonReset: false, CombatBonus: 0,
		Description: "永不过期：解锁五行金纹脚底阵纹与 260 外观币。",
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
		ID: "bundle_spring_collection", Name: "新春招财典藏补齐包（缺口8.5折）",
		ItemIDs:     []string{"skin_caishen_xiaoman", "room_spring_fortune", "resonance_spring_lantern", "banner_jade_gourd", "mvp_golden_toad", "frame_spring_knot", "emote_spring_pack"},
		DiscountBps: 8500, CombatBonus: 0,
		Description: "Steam 式智能补齐：只按尚未拥有的件数计算 8.5 折，绝不重复收费（0 数值）。",
	},
	{
		ID: "bundle_battle_showcase", Name: "开黑排面三件套补齐包（缺口8.5折）",
		ItemIDs:     []string{"sigil_wuxing_gold", "sigil_lotus_jade", "card_frame_fortune"},
		DiscountBps: 8500, CombatBonus: 0,
		Description: "脚底阵纹 + 约战卡底纹全队高频曝光组合，按缺失项自动 8.5 折（0 数值）。",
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
	WeeklyRewardedAdCap      = 14  // UTC+8 Monday 05:00 weekly cap (anti-chore: zero daily reset!)
	WeeklyTrialAdCap         = 7   // Weekly cap for ad-renewed 1h cosmetic trials
	WeeklyCelebrationCoinCap = 200 // Account weekly cap for claiming teammates' room fireworks
	TrialDurationSeconds     = 3600
	CelebrationRewardCoins   = 20
	FireworkPriceCoins       = 30
	MaxChallengeCardsPerUser = 10
)

// ValidateFairCatalog enforces zero Pay-to-Win and zero gacha-for-power at startup and purchase time.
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
	}
	for _, vol := range PassBookshelfCatalog {
		if vol.CombatBonus != 0 || vol.SeasonReset || !vol.NeverExpires {
			return fmt.Errorf("fair monetization violation: pass volume %s violates never-expire/zero-P2W", vol.ID)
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
	return nil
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
	case "skin", "room_theme", "resonance_fx", "formation_sigil", "share_card_skin", "banner", "mvp_pose", "avatar_frame", "emote_pack":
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
