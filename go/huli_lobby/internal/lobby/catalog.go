package lobby

import "fmt"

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
	SeasonReset      bool   `json:"seasonReset"`      // HARD INVARIANT: FALSE for passes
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

type SpiritMeta struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	PortraitKey string `json:"portraitKey"`
	Description string `json:"description"`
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
	{ID: "char_001", Name: "葫小满", Role: "dps", PortraitKey: "delivery/characters/char_001-master-1536.png", Description: "青玉剑诀主攻仙灵，正常游玩即解锁，零抽卡门槛。"},
	{ID: "char_002", Name: "桃枝", Role: "aoe", PortraitKey: "delivery/characters/char_002-master-1536.png", Description: "桃华群攻与春风净邪，擅长清剿妖潮与提速。"},
	{ID: "char_003", Name: "砚山", Role: "tank", PortraitKey: "delivery/characters/char_003-master-1536.png", Description: "玄砚护盾与专属援护守势，守护全队阵线。"},
	{ID: "char_004", Name: "铃溪", Role: "healer", PortraitKey: "delivery/characters/char_004-master-1536.png", Description: "清铃灵泉治疗与净莲驱散，稳定团队续航。"},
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
		Description: "购买后永久有效、绝不赛季清零逼肝，随时打几局即可逐步领满 1~4 档纯外观奖励。",
	},
}

var NeverExpirePassTiers = []PassTier{
	{Tier: 1, RequiredXP: 100, RewardItemID: "frame_spring_knot", RewardName: "盘长中国结头像框", RewardCoins: 40, CombatBonus: 0},
	{Tier: 2, RequiredXP: 250, RewardItemID: "emote_spring_pack", RewardName: "新春贺岁联机表情包", RewardCoins: 50, CombatBonus: 0},
	{Tier: 3, RequiredXP: 450, RewardItemID: "banner_jade_gourd", RewardName: "青玉葫芦入场战旗", RewardCoins: 60, CombatBonus: 0},
	{Tier: 4, RequiredXP: 700, RewardItemID: "mvp_golden_toad", RewardName: "金蟾纳福结算 MVP 动作", RewardCoins: 100, CombatBonus: 0},
}

var AchievementCatalog = []AchievementDef{
	{ID: "first_coop_win", Name: "葫门初捷", Description: "完成首次联机或单人秘境告捷", RewardCoins: 60},
	{ID: "spring_shared_party", Name: "招财同欢", Description: "在共享新春招财主题房间完成一次联机秘境", RewardCoins: 80},
	{ID: "boss_mozhao_slayer", Name: "镇伏墨沼魁", Description: "击败首领墨沼魁", RewardCoins: 80},
	{ID: "endless_survivor", Name: "无尽问道", Description: "在无尽试炼模式通关至少 3 波并成功撤离或告捷", RewardCoins: 100},
	{ID: "no_down_clear", Name: "金身不破", Description: "全员零阵亡完成秘境", RewardCoins: 80},
}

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
	for _, pt := range NeverExpirePassTiers {
		if pt.CombatBonus != 0 {
			return fmt.Errorf("fair monetization violation: pass tier %d has combatBonus=%d (must be 0)", pt.Tier, pt.CombatBonus)
		}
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
