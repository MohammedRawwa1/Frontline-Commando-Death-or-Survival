package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ─── Shop Request Types ──────────────────────────────────────────────

type shopBuyReq struct {
	ShopItemID   string `json:"shop_item_id"`
	CurrencyType string `json:"currency_type"` // "war-cn" or "war-$$"
}

type exchangeReq struct {
	From   string `json:"from"`
	Amount int64  `json:"amount"`
}

// ═════════════════════════════════════════════════════════════════════
// SHOP — Item listing, categories, featured, daily deals
// ═════════════════════════════════════════════════════════════════════

// handleShopItems returns all shop items available to this player (level-gated).
func (s *Server) handleShopItems(w http.ResponseWriter, r *http.Request, p *Player) {
	category := r.URL.Query().Get("category")
	items, err := game.GetShopItems(r.Context(), s.pool, category, p.Level)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

// handleShopFeatured returns currently featured/promoted items.
func (s *Server) handleShopFeatured(w http.ResponseWriter, r *http.Request, p *Player) {
	items, err := game.GetShopItems(r.Context(), s.pool, "featured", p.Level)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"featured": items, "count": len(items)})
}

// handleShopDailyDeals returns currently active daily deal items.
func (s *Server) handleShopDailyDeals(w http.ResponseWriter, r *http.Request, p *Player) {
	items, err := game.GetDailyDeals(r.Context(), s.pool)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"daily": items, "count": len(items)})
}

// handleShopCategories returns all available categories with item counts.
func (s *Server) handleShopCategories(w http.ResponseWriter, r *http.Request, p *Player) {
	categories := []map[string]any{
		{"id": "featured", "name": "🌟 Featured", "icon": "🌟", "count": 0},
		{"id": "weapons", "name": "🔫 Weapons", "icon": "🔫", "count": 0},
		{"id": "attachments", "name": "🔧 Attachments", "icon": "🔧", "count": 0},
		{"id": "armor", "name": "🛡️ Armor", "icon": "🛡️", "count": 0},
		{"id": "crates", "name": "📦 Crates", "icon": "📦", "count": 0},
		{"id": "boosts", "name": "⚡ Boosts", "icon": "⚡", "count": 0},
		{"id": "materials", "name": "🔩 Materials", "icon": "🔩", "count": 0},
		{"id": "bundles", "name": "🎁 Bundles", "icon": "🎁", "count": 0},
		{"id": "daily_deals", "name": "⏰ Daily Deals", "icon": "⏰", "count": 0},
	}
	for i := range categories {
		items, err := game.GetShopItems(r.Context(), s.pool, categories[i]["id"].(string), p.Level)
		if err == nil {
			categories[i]["count"] = len(items)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": categories})
}

// ─── Shop Purchase ──────────────────────────────────────────────────

// handleShopBuy processes a purchase with dual-currency checkout.
func (s *Server) handleShopBuy(w http.ResponseWriter, r *http.Request, p *Player) {
	var req shopBuyReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.ShopItemID == "" || len(req.ShopItemID) > 64 {
		errorJSON(w, http.StatusUnprocessableEntity, "shop_item_id required")
		return
	}
	if req.CurrencyType == "" {
		req.CurrencyType = "war-cn"
	}
	if req.CurrencyType != "war-cn" && req.CurrencyType != "war-$$" {
		errorJSON(w, http.StatusUnprocessableEntity, "currency_type must be 'war-cn' or 'war-$$'")
		return
	}

	item, err := game.GetShopItemByID(r.Context(), s.pool, req.ShopItemID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "item not found")
		return
	}

	var price int64
	var currencyType game.CurrencyType
	if req.CurrencyType == "war-$$" {
		price = item.PriceDiamonds
		currencyType = game.CurrencyDiamonds
	} else {
		price = item.PriceCN
		currencyType = game.CurrencyCoins
	}

	if price <= 0 {
		errorJSON(w, http.StatusUnprocessableEntity, "this item cannot be purchased with "+req.CurrencyType)
		return
	}

	if err := game.ValidateShopPurchase(r.Context(), s.pool, p.ID, item, currencyType, p.Level); err != nil {
		switch err {
		case game.ErrLevelTooLow:
			errorJSON(w, http.StatusUnprocessableEntity, "level too low")
		case game.ErrPurchaseLimit:
			errorJSON(w, http.StatusConflict, "purchase limit reached")
		case game.ErrInsufficientFunds:
			errorJSON(w, http.StatusUnprocessableEntity, "insufficient "+string(currencyType))
		default:
			errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		}
		return
	}

	switch currencyType {
	case game.CurrencyCoins:
		if err := game.SpendCoins(r.Context(), s.pool, p.ID, price); err != nil {
			errorJSON(w, http.StatusUnprocessableEntity, "insufficient coins")
			return
		}
	case game.CurrencyDiamonds:
		if err := game.SpendDiamonds(r.Context(), s.pool, p.ID, price); err != nil {
			errorJSON(w, http.StatusUnprocessableEntity, "insufficient diamonds")
			return
		}
	}

	if item.IsBundle {
		bundle := game.GetBundleContents(item.ItemID)
		if bundle != nil {
			for _, bi := range bundle.Items {
				if bi.ItemType == "currency" {
					if bi.ItemID == "war-cn" {
						_ = game.AddCoins(r.Context(), s.pool, p.ID, int64(bi.Quantity))
					} else if bi.ItemID == "war-$$" {
						_ = game.AddDiamonds(r.Context(), s.pool, p.ID, int64(bi.Quantity))
					}
				} else {
					_, _ = s.pool.Exec(r.Context(), `
						INSERT INTO player_inventory (player_id, item_type, item_id, quantity)
						VALUES ($1, $2, $3, $4)
						ON CONFLICT (player_id, item_type, item_id) DO UPDATE SET quantity = player_inventory.quantity + $4`,
						p.ID, bi.ItemType, bi.ItemID, bi.Quantity)
				}
			}
		}
	} else if item.ItemType == "currency" {
		if item.ItemID == "war-cn" {
			_ = game.AddCoins(r.Context(), s.pool, p.ID, int64(item.ItemQuantity))
		} else if item.ItemID == "war-$$" {
			_ = game.AddDiamonds(r.Context(), s.pool, p.ID, int64(item.ItemQuantity))
		}
	} else if item.ItemType == "camo" {
		// Camo purchases: unlock the camo via AcquireCamoFromCrate (bypasses challenge)
		alreadyOwned, err := game.AcquireCamoFromCrate(r.Context(), s.pool, p.ID, item.ItemID)
		if err != nil {
			errorJSON(w, http.StatusInternalServerError, "failed to acquire camo")
			return
		}
		if alreadyOwned {
			// Duplicate protection — refund the exact purchase price in the same currency
			if currencyType == game.CurrencyCoins {
				_ = game.AddCoins(r.Context(), s.pool, p.ID, price)
			} else {
				_ = game.AddDiamonds(r.Context(), s.pool, p.ID, price)
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status":    "already_owned",
				"item_name": item.Name,
				"refund":    price,
			})
			return
		}
	} else {
		_, _ = s.pool.Exec(r.Context(), `
			INSERT INTO player_inventory (player_id, item_type, item_id, quantity)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (player_id, item_type, item_id) DO UPDATE SET quantity = player_inventory.quantity + $4`,
			p.ID, item.ItemType, item.ItemID, item.ItemQuantity)
	}

	_ = game.RecordPurchase(r.Context(), s.pool, p.ID, item.ID, item.ItemType, item.ItemID,
		item.ItemQuantity, currencyType, price, p.Level)

	wallet, _ := game.GetWallet(r.Context(), s.pool, p.ID)
	var newBalance int64
	if currencyType == game.CurrencyCoins {
		newBalance = wallet.Coins
	} else {
		newBalance = wallet.Diamonds
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "purchased",
		"item_name":   item.Name,
		"rarity":      item.Rarity,
		"currency":    currencyType,
		"price_paid":  price,
		"new_balance": newBalance,
	})
}

// ═════════════════════════════════════════════════════════════════════
// WALLET & EXCHANGE
// ═════════════════════════════════════════════════════════════════════

// handleWalletView returns the player's complete wallet with both currencies.
func (s *Server) handleWalletView(w http.ResponseWriter, r *http.Request, p *Player) {
	wallet, err := game.GetWallet(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"wallet": wallet,
		"display": map[string]any{
			"coins":    map[string]any{"code": "war-cn", "symbol": "🪙", "name": "Coins", "balance": wallet.Coins},
			"diamonds": map[string]any{"code": "war-$$", "symbol": "💎", "name": "Diamonds", "balance": wallet.Diamonds},
		},
		"rates": map[string]any{
			"coins_to_diamonds": 200,
		},
	})
}

// handleExchangeCurrency converts coins to diamonds at the exchange rate.
func (s *Server) handleExchangeCurrency(w http.ResponseWriter, r *http.Request, p *Player) {
	var req exchangeReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.From != "war-cn" && req.From != "war-$$" {
		errorJSON(w, http.StatusUnprocessableEntity, "from must be 'war-cn' or 'war-$$'")
		return
	}
	if req.Amount <= 0 || req.Amount > 10000 {
		errorJSON(w, http.StatusUnprocessableEntity, "amount must be between 1 and 10000")
		return
	}

	rate := int64(200)
	if err := game.ExchangeCoinsToDiamonds(r.Context(), s.pool, p.ID, req.Amount, rate); err != nil {
		if err == game.ErrInsufficientFunds {
			errorJSON(w, http.StatusUnprocessableEntity, "insufficient coins")
			return
		}
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	wallet, _ := game.GetWallet(r.Context(), s.pool, p.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "exchanged",
		"received":    req.Amount,
		"currency":    "war-$$",
		"coins_spent": req.Amount * rate,
		"new_wallet":  wallet,
	})
}

// handlePurchaseHistory returns the player's recent purchase history.
func (s *Server) handlePurchaseHistory(w http.ResponseWriter, r *http.Request, p *Player) {
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	records, err := game.GetPurchaseHistory(r.Context(), s.pool, p.ID, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"history": records, "count": len(records)})
}
