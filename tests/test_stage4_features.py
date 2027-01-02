#!/usr/bin/env python3
"""Offline unit tests for xogram Stage 4 features:
1. Fake Stars v2.0: local balance sync, visual paid messages (sendMessage/sendMedia/sendMultiMedia),
   accurate balance deduction, TL_updateMessageID + TL_updateStarsBalance response,
   transaction history injection, and untouched free messages.
2. Fake NFT Gifts v2.5: instant in-place notify_gifts_changed() on mint/upgrade/craft/save/pin,
   mutual #xgnft v1| friend vault sharing, community badge registration, and friend profile gift injection.
3. Bypass runner.py live ping/route stats fields.
"""

from __future__ import annotations

import atexit
import importlib.machinery
import importlib.util
import os
import shutil
import sys
import tempfile
import types
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PY_ROOT = ROOT / "client" / "Telegram" / "SourceFiles" / "xogram" / "python"
sys.path.insert(0, str(PY_ROOT))

_TMP_DIR = tempfile.mkdtemp(prefix="xogram-s4-test-")
atexit.register(shutil.rmtree, _TMP_DIR, True)
os.environ["XOGRAM_FAKE_DIR"] = _TMP_DIR

from base_plugin import HookStrategy  # noqa: E402
from xogram_runtime import native, schema, tl  # noqa: E402


def _load_plugin_module(path: Path, mod_name: str):
    loader = importlib.machinery.SourceFileLoader(mod_name, str(path))
    spec = importlib.util.spec_from_loader(mod_name, loader)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[mod_name] = mod
    loader.exec_module(mod)
    return mod


def _bind_settings(plugin):
    store = {}
    plugin.get_setting = lambda k, default=None: store.get(k, default)
    plugin.set_setting = lambda k, v, reload_settings=False: store.__setitem__(k, v)
    plugin.add_hook = lambda *a, **kw: None
    plugin.remove_hook = lambda *a, **kw: None
    plugin.add_on_send_message_hook = lambda *a, **kw: None
    plugin.remove_on_send_message_hook = lambda *a, **kw: None
    plugin.add_menu_item = lambda *a, **kw: "menu_1"
    plugin.remove_menu_item = lambda *a, **kw: None
    return store


def test_fake_stars_paid_messages():
    TL = schema().by_name
    mod = _load_plugin_module(ROOT / "plugins" / "fake_stars_prank.plugin", "test_fake_stars_mod")
    plugin = mod.FakeStarsPrankPlugin()
    store = _bind_settings(plugin)
    store["enabled"] = True
    store["fake_paid_messages"] = True
    store["preset_idx"] = 0
    store["amount"] = "1000"

    plugin.on_plugin_load()
    assert native.impl.stars_balances.get(0) == 1000, f"Expected initial balance 1000, got {native.impl.stars_balances}"

    # 1. Ordinary free message (allow_paid_stars == 0) MUST pass through untouched!
    free_req = TL["TL_messages_sendMessage"](
        peer=TL["TL_inputPeerUser"](user_id=777, access_hash=0),
        message="hello free",
        random_id=111111,
        allow_paid_stars=0,
    )
    res_free = plugin.pre_request_hook("TL_messages_sendMessage", 0, free_req)
    assert res_free.strategy == HookStrategy.DEFAULT

    # 2. Paid message (allow_paid_stars == 25) -> RESPOND locally, deduct balance to 975!
    paid_req = TL["TL_messages_sendMessage"](
        peer=TL["TL_inputPeerUser"](user_id=777, access_hash=0),
        message="hello paid",
        random_id=222222,
        allow_paid_stars=25,
    )
    res_paid = plugin.pre_request_hook("TL_messages_sendMessage", 0, paid_req)
    assert res_paid.strategy == HookStrategy.RESPOND
    assert res_paid.response is not None
    raw = res_paid.response.serialize()
    parsed = schema().parse(raw)
    upd_types = [type(u).__name__ for u in parsed.updates]
    assert "TL_updateMessageID" in upd_types
    assert "TL_updateStarsBalance" in upd_types
    bal_upd = [u for u in parsed.updates if type(u).__name__ == "TL_updateStarsBalance"][0]
    assert bal_upd.balance.amount == 975
    assert native.impl.stars_balances[0] == 975
    assert store["amount"] == "975"

    # 3. Paid album (TL_messages_sendMultiMedia, 2 items, 50 stars total) -> 975 - 50 = 925!
    album_req = TL["TL_messages_sendMultiMedia"](
        peer=TL["TL_inputPeerUser"](user_id=777, access_hash=0),
        multi_media=tl.ArrayList([
            TL["TL_inputSingleMedia"](media=TL["TL_inputMediaEmpty"](), random_id=333001, message=""),
            TL["TL_inputSingleMedia"](media=TL["TL_inputMediaEmpty"](), random_id=333002, message=""),
        ]),
        allow_paid_stars=50,
    )
    res_album = plugin.pre_request_hook("TL_messages_sendMultiMedia", 0, album_req)
    assert res_album.strategy == HookStrategy.RESPOND
    msg_id_upds = [u for u in res_album.response.updates if type(u).__name__ == "TL_updateMessageID"]
    assert len(msg_id_upds) == 2
    assert native.impl.stars_balances[0] == 925

    # 4. Paid message exceeding balance -> CANCEL cleanly without corrupting balance!
    too_exp = TL["TL_messages_sendMessage"](
        peer=TL["TL_inputPeerUser"](user_id=777, access_hash=0),
        message="too expensive",
        random_id=444444,
        allow_paid_stars=5000,
    )
    res_exp = plugin.pre_request_hook("TL_messages_sendMessage", 0, too_exp)
    assert res_exp.strategy == HookStrategy.CANCEL
    assert native.impl.stars_balances[0] == 925

    # 5. TL_payments_getStarsStatus returns exact 925 balance AND both local paid transactions!
    status_resp = TL["TL_payments_starsStatus"](
        balance=TL["TL_starsAmount"](amount=0, nanos=0),
        history=tl.ArrayList(),
        chats=tl.ArrayList(),
        users=tl.ArrayList(),
    )
    res_st = plugin.post_request_hook("TL_payments_getStarsStatus", 0, status_resp, None)
    assert res_st.strategy == HookStrategy.MODIFY
    assert res_st.response.balance.amount == 925
    assert len(res_st.response.history) == 2
    assert res_st.response.history[0].amount.amount == -50
    assert res_st.response.history[0].paid_messages == 2
    assert res_st.response.history[1].amount.amount == -25
    assert res_st.response.history[1].paid_messages == 1
    print("TEST 1 (Fake Stars Paid Messages & Wallet Ledger): PASS")


def test_fake_nft_instant_refresh_and_mutual_sharing():
    TL = schema().by_name
    mod = _load_plugin_module(ROOT / "plugins" / "fake_nft_gifts_prank.plugin", "test_fake_nft_mod")
    plugin = mod.FakeNftGiftsPrankPlugin()
    store = _bind_settings(plugin)
    store["hook_enabled"] = True
    store["guaranteed_craft"] = True
    store["xogram_badge_label"] = "✦ Founder"

    native.impl.gift_refreshes = []
    native.impl.community_peers = {}
    plugin.on_plugin_load()

    # 1. Grant regular gift -> instant notify_gifts_changed!
    reg = plugin.grant_regular_gift(account=0, query="Pepe")
    assert len(native.impl.gift_refreshes) >= 1
    prev_n = len(native.impl.gift_refreshes)

    # 2. Native upgrade -> RESPOND + instant notify_gifts_changed!
    upg_req = TL["TL_payments_upgradeStarGift"](
        stargift=TL["TL_inputSavedStarGiftUser"](msg_id=reg["msg_id"])
    )
    upg_res = plugin.pre_request_hook("TL_payments_upgradeStarGift", 0, upg_req)
    assert upg_res.strategy == HookStrategy.RESPOND
    assert len(native.impl.gift_refreshes) > prev_n

    # 3. Share vault card round-trip -> import friend's vault -> badge + friend profile gifts!
    friend_uid = 424242
    card = mod._encode_vault_card(
        user_id=friend_uid,
        owner_name="Alex Friend",
        role="friend",
        badge_label="✦ xogram Friend",
        gifts=[g for g in plugin._vault["gifts"] if g.get("upgraded")],
    )
    assert "#xgnft v1|" in card
    imported = plugin.import_peer_vault_card(card, account=0, notify_toast=False)
    assert imported is not None
    assert imported["user_id"] == friend_uid
    assert imported["count"] == 1
    assert friend_uid in native.impl.community_peers
    assert native.impl.community_peers[friend_uid]["gifts_count"] == 1

    # 4. Opening friend's profile Gifts tab injects friend's NFT with friend as owner!
    req_friend_gifts = TL["TL_payments_getSavedStarGifts"](
        peer=TL["TL_inputPeerUser"](user_id=friend_uid, access_hash=0),
        offset="",
        limit=50,
    )
    plugin.pre_request_hook("TL_payments_getSavedStarGifts", 0, req_friend_gifts)
    empty_resp = TL["TL_payments_savedStarGifts"](
        count=0,
        gifts=tl.ArrayList(),
        chats=tl.ArrayList(),
        users=tl.ArrayList(),
    )
    post_res = plugin.post_request_hook("TL_payments_getSavedStarGifts", 0, empty_resp, None)
    assert post_res.strategy == HookStrategy.MODIFY
    assert len(post_res.response.gifts) == 1
    friend_gift = post_res.response.gifts[0].gift
    assert friend_gift.owner_id.user_id == friend_uid
    assert friend_gift.owner_name == "Alex Friend"

    # 5. Opening friend's NFT sheet by slug works too!
    slug_req = TL["TL_payments_getUniqueStarGift"](slug=friend_gift.slug)
    slug_res = plugin.pre_request_hook("TL_payments_getUniqueStarGift", 0, slug_req)
    assert slug_res.strategy == HookStrategy.RESPOND
    assert slug_res.response.gift.owner_id.user_id == friend_uid
    print("TEST 2 (NFT Instant Refresh & Mutual Friend Vault/Badges): PASS")


def test_bypass_runner_ping_fields():
    src = (PY_ROOT / "xogram_ws_proxy" / "runner.py").read_text(encoding="utf-8")
    compile(src, "runner.py", "exec")
    assert '"ping_ms"' in src
    assert '"route"' in src
    assert "async def _ping_probe" in src
    print("TEST 3 (Bypass runner.py Live Ping Probe Syntax & Fields): PASS")


if __name__ == "__main__":
    test_fake_stars_paid_messages()
    test_fake_nft_instant_refresh_and_mutual_sharing()
    test_bypass_runner_ping_fields()
    print("ALL STAGE 4 TESTS PASSED!")
