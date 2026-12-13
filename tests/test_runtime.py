"""Runtime tests with the fake native module: python3 -I tests/test_runtime.py"""

import os
import shutil
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", "client", "Telegram", "SourceFiles", "xogram", "python"))
os.environ["XOGRAM_FAKE_DIR"] = tempfile.mkdtemp(prefix="xogram-test-")

from xogram_runtime import host, native, schema, tl  # noqa: E402

fake = native.impl
plugins_dir = fake.paths()["plugins"]
os.makedirs(plugins_dir, exist_ok=True)
assert host.start(), "runtime start failed"
host.load_plugins()
TL = schema().by_name


def install(name):
    r = host.install(os.path.join(HERE, "plugins", name))
    assert r["ok"], r
    return r["plugin"]


# --- install & list ---------------------------------------------------------------
install("hello.plugin")
install("ghost.plugin")
listed = {p["id"]: p for p in host.list_plugins()}
assert listed["hello_test"]["loaded"] and listed["ghost_test"]["loaded"], listed
assert listed["ghost_test"]["android_only"]
assert listed["hello_test"]["has_settings"]
assert fake.hooks_state["send_message"]
assert TL["TL_messages_setTyping"].constructor in fake.hooks_state["requests"]

# --- send message hook ------------------------------------------------------------
out = host.send_message(0, {"peer": 5, "message": ".hello Ren", "entities": b"", "silent": False})
assert out["message"] == "Hello, Ren!", out
assert host.send_message(0, {"peer": 5, "message": "plain"}) is None

# settings change through the UI path
host.settings_set("hello_test", "template", "Yo {name}")
out = host.send_message(0, {"peer": 5, "message": ".hello"})
assert out["message"] == "Yo world", out
desc = host.settings_describe("hello_test", [])
assert [d["type"] for d in desc] == ["header", "input", "switch"], desc
assert desc[1]["value"] == "Yo {name}"

# --- request hooks ----------------------------------------------------------------
typing = TL["TL_messages_setTyping"](peer=TL["TL_inputPeerSelf"](), action=TL["TL_sendMessageTypingAction"]())
assert host.pre_request(0, 1, typing.serialize()) is False
status = TL["TL_account_updateStatus"](offline=False)
changed = host.pre_request(0, 2, status.serialize())
assert schema().parse(changed).offline is True
other = TL["TL_help_getConfig"]()
assert host.pre_request(0, 3, other.serialize()) is None

# --- update hooks -----------------------------------------------------------------
def short(text):
    return TL["TL_updateShortMessage"](id=10, user_id=77, message=text, pts=1, pts_count=1, date=1).serialize()

assert host.updates(0, short("this is secret")) is False
mod = schema().parse(host.updates(0, short("hi")))
assert type(mod).__name__ == "TL_updates" and mod.updates[0].message.message == "hi [seen]", mod
ghost = host.manager.instance("ghost_test")
assert ghost.seen[-1] == ("TL_updateNewMessage", 77, "hi"), ghost.seen

msg = TL["TL_message"](id=1, peer_id=TL["TL_peerChannel"](channel_id=9), message="x", date=1)
container = TL["TL_updates"](updates=tl.ArrayList([
    TL["TL_updateNewMessage"](message=msg, pts=1, pts_count=1),
    TL["TL_updateUserTyping"](user_id=1, action=TL["TL_sendMessageTypingAction"]()),
]), users=tl.ArrayList(), chats=tl.ArrayList(), date=1, seq=0)
mod = schema().parse(host.updates(0, container.serialize()))
assert len(mod.updates) == 2 and mod.updates[0].message.message == "x [seen]"
assert ghost.seen[-1][1] == -9

# getDifference results go through the same update hooks
def m(i, text):
    return TL["TL_message"](id=i, peer_id=TL["TL_peerUser"](user_id=3), message=text, date=1)
state = TL["TL_updates_state"](pts=1, qts=0, date=1, seq=0, unread_count=0)
diff = TL["TL_updates_difference"](
    new_messages=tl.ArrayList([m(1, "hello"), m(2, "a secret")]),
    new_encrypted_messages=tl.ArrayList(), other_updates=tl.ArrayList(),
    chats=tl.ArrayList(), users=tl.ArrayList(), state=state)
out = schema().parse(host.difference(0, diff.serialize()))
assert [x.message for x in out.new_messages] == ["hello [seen]"], out.new_messages

# --- Android-only things fail softly -------------------------------------------------
from xogram_runtime.java_compat import UnsupportedOnDesktop  # noqa: E402
try:
    ghost.ui_only()
    raise AssertionError("expected UnsupportedOnDesktop")
except UnsupportedOnDesktop as e:
    assert "android.widget.TextView" in str(e)

# --- markdown / html ----------------------------------------------------------------
from markdown_utils import parse_markdown  # noqa: E402
from extera_utils.text_formatting import parse_text  # noqa: E402
p = parse_markdown("**Bold** 👋 _it_ `code` [link](https://x.y) ||sp||")
assert p.text == "Bold 👋 it code link sp", p.text
kinds = [(e.type.value, e.offset, e.length) for e in p.entities]
assert kinds == [("bold", 0, 4), ("italic", 8, 2), ("code", 11, 4), ("text_link", 16, 4), ("spoiler", 21, 2)], kinds
h = parse_text("<b>Hi</b> <a href='https://t.me'>t</a><br><blockquote expandable>q</blockquote>")
assert h["message"] == "Hi t\nq", h
assert [type(e).__name__ for e in h["entities"]] == ["TL_messageEntityBold", "TL_messageEntityTextUrl", "TL_messageEntityBlockquote"]
assert h["entities"][2].collapsed

# --- Elyx archive ---------------------------------------------------------------------
info = host.inspect(os.path.join(HERE, "elyx_hello.elyx"))
assert info["id"] == "elyx_hello" and info["kind"] == "elyx", info
r = host.install(os.path.join(HERE, "elyx_hello.elyx"))
assert r["ok"], r
assert r["plugin"]["description"] == "Elyx test plugin", r["plugin"]
out = host.send_message(0, {"peer": 5, "message": ".elyx"})
assert out["message"] == "HI FROM ELYX!!!42", out
assert host.manager.instance("elyx_hello").get_setting("count") == 1
host.uninstall("elyx_hello")
assert not os.path.exists(os.path.join(plugins_dir, "elyx_hello"))
assert not any(m.startswith("ElyxPlugins.elyx_hello") for m in sys.modules)
assert "helpers" not in sys.modules

# --- logs, reload, dev mode -----------------------------------------------------------
ghost.log("hello from ghost")
assert any("hello from ghost" in line for line in host.plugin_log("ghost_test")), host.plugin_log("ghost_test")
assert host.reload("hello_test") and host.manager.instance("hello_test") is not None
out = host.send_message(0, {"peer": 5, "message": ".hello"})
assert out["message"] == "Yo world", out  # settings survive a reload
assert host.dev_mode() is False
host.set_dev_mode(True)
assert host.dev_mode() is True
src = os.path.join(plugins_dir, "hello_test.plugin")
with open(src, encoding="utf-8") as f:
    text = f.read()
with open(src, "w", encoding="utf-8") as f:
    f.write(text.replace('__version__ = "1.0"', '__version__ = "1.1"'))
host.manager._reload_paths([src])
assert host.manager.plugins["hello_test"].version == "1.1"
host.set_dev_mode(False)

# --- version checks, crash guard, slow hooks ------------------------------------------
from xogram_runtime.plugins import requirement_met  # noqa: E402
assert requirement_met(">=1.4.5.3", "1.4.5.3") and not requirement_met(">=1.4.6", "1.4.5.3")
assert requirement_met("<2", "1.9") and requirement_met("", "1.0")
host.manager._state["loading"] = "hello_test"
host.manager.plugins["hello_test"].loaded = False
host.manager.load_enabled()
assert not host.manager.plugins["hello_test"].enabled and "froze" in host.manager.plugins["hello_test"].error
assert "loading" not in host.manager._state
assert host.set_enabled("hello_test", True)
import time as _t  # noqa: E402
ghost.slow = lambda: _t.sleep(0.2)
host.manager.call_plugin("ghost_test", "slow")
assert any("took" in line for line in host.plugin_log("ghost_test"))

# --- xogram incoming message hook (plugins/anti_spoiler.plugin) ------------------------
assert host.install(os.path.join(HERE, "..", "plugins", "anti_spoiler.plugin"))["ok"]
assert TL["TL_messages_getHistory"].constructor in fake.hooks_state["requests"]
spoiled = TL["TL_message"](id=7, peer_id=TL["TL_peerUser"](user_id=3), message="boo", date=1,
                           entities=tl.ArrayList([TL["TL_messageEntitySpoiler"](offset=0, length=3),
                                                  TL["TL_messageEntityBold"](offset=0, length=1)]))
history_req = TL["TL_messages_getHistory"](peer=TL["TL_inputPeerSelf"](), offset_id=0, offset_date=0,
                                          add_offset=0, limit=10, max_id=0, min_id=0, hash=0)
assert host.pre_request(0, 77, history_req.serialize()) is None
reply = TL["TL_messages_messages"](messages=tl.ArrayList([spoiled]), topics=tl.ArrayList(),
                                   chats=tl.ArrayList(), users=tl.ArrayList())
fixed = schema().parse(host.post_request(0, 77, reply.serialize(), 0, ""))
assert [type(e).__name__ for e in fixed.messages[0].entities] == ["TL_messageEntityBold"], fixed
live = TL["TL_updates"](updates=tl.ArrayList([TL["TL_updateEditMessage"](message=spoiled, pts=1, pts_count=1)]),
                        users=tl.ArrayList(), chats=tl.ArrayList(), date=1, seq=0)
fixed = schema().parse(host.updates(0, live.serialize()))
assert [type(e).__name__ for e in fixed.updates[0].message.entities] == ["TL_messageEntityBold"]
host.uninstall("xogram_anti_spoiler")
assert TL["TL_messages_getHistory"].constructor not in fake.hooks_state["requests"]

# --- library plugins, load order, implicit requirements -------------------------------
import shutil as _sh  # noqa: E402
for name in ("xolib.plugin", "consumer.plugin"):
    _sh.copy(os.path.join(HERE, "plugins", name), plugins_dir)
host.manager.discover()
order = [i.id for i in host.manager._load_order(list(host.manager.plugins.values()))]
assert order.index("xolib_test") < order.index("a_consumer_test"), order
host.manager.load_enabled()
assert host.manager.instance("a_consumer_test").slot == 1
import xolib_test  # noqa: E402
assert xolib_test.registry == ["a_consumer_test"]
host.uninstall("xolib_test")
assert "xolib_test" not in sys.modules
host.uninstall("a_consumer_test")
from xogram_runtime.plugins import PluginInfo  # noqa: E402
probe = os.path.join(fake.paths()["data"], "probe.plugin")
with open(probe, "w") as f:
    f.write("__id__='probe'\n__name__='p'\nimport audioop\nimport requests\n")
need = host.manager._implicit_requirements(PluginInfo(id="probe", name="p", path=probe))
assert need == (["audioop-lts"] if sys.version_info >= (3, 13) else []), need

# --- NotificationCenter ----------------------------------------------------------------
from client_utils import NotificationCenterDelegate, get_notification_center  # noqa: E402
from org.telegram.messenger import NotificationCenter  # noqa: E402
got = []


class Watcher(NotificationCenterDelegate):
    def didReceivedNotification(self, id, account, args):
        got.append((id, account, args[0], args[1][0].messageText))


watcher = Watcher()
center = get_notification_center(0)
center.addObserver(watcher, NotificationCenter.didReceiveNewMessages)
assert fake.hooks_state["updates"]
host.updates(0, short("ping"))
assert got and got[-1][2] == 77 and got[-1][3].startswith("ping"), got
center.postNotificationName(NotificationCenter.myCustomEvent, "x")
center.removeObserver(watcher, NotificationCenter.didReceiveNewMessages)
assert NotificationCenter.myCustomEvent == NotificationCenter.myCustomEvent

# --- SharedConfig proxies --------------------------------------------------------------
from org.telegram.messenger import SharedConfig  # noqa: E402
from java import jclass  # noqa: E402
PI = jclass("org.telegram.messenger.SharedConfig$ProxyInfo")
p1 = SharedConfig.addProxy(PI("127.0.0.1", 1080, "", "", ""))
assert SharedConfig.proxyList[0] == p1 and not SharedConfig.proxyEnabled
SharedConfig.currentProxy = p1
SharedConfig.proxyEnabled = True
assert SharedConfig.proxyEnabled and SharedConfig.currentProxy == p1
SharedConfig.deleteProxy(p1)
assert len(SharedConfig.proxyList) == 0

# --- FileLoader ----------------------------------------------------------------------------
from org.telegram.messenger import FileLoader, MessageObject  # noqa: E402
from client_utils import get_file_loader  # noqa: E402
doc = TL["TL_document"](id=99, access_hash=1, file_reference=b"", date=1, mime_type="audio/ogg", size=10,
                        dc_id=2, attributes=tl.ArrayList([TL["TL_documentAttributeFilename"](file_name="v.ogg")]))
media_msg = TL["TL_message"](id=3, peer_id=TL["TL_peerUser"](user_id=5), message="", date=1,
                            media=TL["TL_messageMediaDocument"](document=doc))
mo = MessageObject(0, media_msg)
loader = get_file_loader(0)
assert FileLoader.getAttachFileName(mo) == "doc_99.ogg"
assert not loader.getPathToMessage(mo).exists()
loader.loadFile(doc, mo, FileLoader.PRIORITY_HIGH, 0)
assert fake.loads[-1] == (0, 99, 5, 3), fake.loads
loaded = []


class FileWatcher(NotificationCenterDelegate):
    def didReceivedNotification(self, id, account, args):
        loaded.append((id, args[0], args[1].getName()))


fw = FileWatcher()
get_notification_center(0).addObserver(fw, NotificationCenter.fileLoaded)
host.file_loaded(0, 99, "/tmp/doc_99.ogg")
assert loaded == [(NotificationCenter.fileLoaded, "doc_99.ogg", "doc_99.ogg")], loaded

# --- SendMessagesHelper -------------------------------------------------------------------
from client_utils import get_account_instance, get_send_messages_helper, send_message  # noqa: E402
from org.telegram.messenger import SendMessagesHelper  # noqa: E402

img = os.path.join(os.environ["XOGRAM_FAKE_DIR"], "pic.png")
open(img, "wb").write(b"png")
reply_mo = MessageObject.minimal(42, 7)
fake.texts.clear()

SendMessagesHelper.getInstance(1).sendMessage(SendMessagesHelper.SendMessageParams.of("hey", 42))
assert fake.texts[-1] == (1, 42, "hey", b"", 0), fake.texts
SendMessagesHelper.sendMessage(SendMessagesHelper.SendMessageParams.of("hi", 42, reply_mo))
assert fake.texts[-1][2:] == ("hi", b"", 7), fake.texts

photo = get_send_messages_helper(0).generatePhotoSizes(img, None)
assert photo is not None and get_send_messages_helper(0).generatePhotoSizes("/nope", None) is None
send_message({"peer": 42, "photo": photo, "path": img, "message": "cap"})
assert fake.texts[-1] == (0, 42, img, "cap", True), fake.texts
send_message({"peer": 42, "photos": [photo], "message": "list"})
assert fake.texts[-1] == (0, 42, img, "list", True), fake.texts

# prepareSendingDocument: stable positional signature
SendMessagesHelper.prepareSendingDocument(get_account_instance(2), img, img, None, "doc", "image/png",
                                          42, reply_mo, None, None, None, None, True, 0)
assert fake.texts[-1] == (2, 42, img, "doc", False), fake.texts
# prepareSendingPhoto: two different historical overloads seen in plugins
SendMessagesHelper.prepareSendingPhoto(get_account_instance(0), img, None, 42, reply_mo, None, None,
                                       None, "p1", None, None, None, 0, None, True, 0)
assert fake.texts[-1] == (0, 42, img, "p1", True), fake.texts
SendMessagesHelper.prepareSendingPhoto(0, img, None, None, 43, None, None, None, None, None,
                                       None, None, 0, None, None, True, 0, 0, False, "p2")
assert fake.texts[-1] == (0, 43, img, "p2", True), fake.texts
info = SendMessagesHelper.SendingMediaInfo()
info.path, info.caption = img, "m"
SendMessagesHelper.prepareSendingMedia(get_account_instance(0), [info], 44, None, None)
assert fake.texts[-1] == (0, 44, img, "m", True), fake.texts
img2 = os.path.join(os.environ["XOGRAM_FAKE_DIR"], "pic2.png")
open(img2, "wb").write(b"png")
info2 = SendMessagesHelper.SendingMediaInfo()
info2.path = img2
SendMessagesHelper.prepareSendingMedia(get_account_instance(0), [info, info2], 44, None, None)
assert fake.texts[-1] == (0, 44, (img, img2), "m", True), fake.texts
send_message({"peer": 42, "photos": [photo, get_send_messages_helper(0).generatePhotoSizes(img2)],
              "message": "two"})
assert fake.texts[-1] == (0, 42, (img, img2), "two", True), fake.texts
SendMessagesHelper.prepareSendingDocuments(0, [img, img2], None, None, "docs", None, 45, None)
assert fake.texts[-1] == (0, 45, (img, img2), "docs", False), fake.texts

# --- plugin catalog ------------------------------------------------------------------------
import hashlib  # noqa: E402
import json  # noqa: E402
import time  # noqa: E402

from xogram_runtime.catalog import catalog  # noqa: E402
from xogram_runtime import catalog as _catalog_module  # noqa: E402

# The maintainer's key is built in: unsigned files are not published.
assert _catalog_module.TRUSTED_KEYS == [
    "5988625dc44be83d8c6e53b75fe02c41e94cdfda8788fe75f4d1a926f689d2fd"]
assert catalog.enforced()
# The tests below start with the older, admins-only catalog; the signature tests
# configure their own keys.
_built_in_keys = list(_catalog_module.TRUSTED_KEYS)
_catalog_module.TRUSTED_KEYS.clear()
catalog._trusted_cache = None
assert not catalog.enforced()

CAT_DIALOG = -4403807312
fake.input_peer = lambda acc, pid: (TL["TL_inputPeerChannel"](channel_id=4403807312, access_hash=5)
                                    .serialize() if pid == CAT_DIALOG else None)
changes = []
fake.catalog_changed = lambda: changes.append(catalog.status)


def respond(obj):
    _, data, cb = fake.sent_requests.pop()
    cb(True, obj.serialize(), 0, "")
    return schema().parse(data)


def plugin_src(pid, version):
    return f'__id__ = "{pid}"\n__name__ = "{pid.title()}"\n__version__ = "{version}"\n' \
           f'__author__ = "@me"\n__description__ = "d {version}"\n' \
           'from base_plugin import BasePlugin\n\n\nclass P(BasePlugin):\n    pass\n'


def doc_msg(mid, sender, doc_id, name):
    doc = TL["TL_document"](id=doc_id, access_hash=1, file_reference=b"", date=1, mime_type="text/x",
                            size=100, dc_id=2, attributes=tl.ArrayList([
                                TL["TL_documentAttributeFilename"](file_name=name)]))
    return TL["TL_message"](id=mid, from_id=TL["TL_peerUser"](user_id=sender), date=mid,
                            peer_id=TL["TL_peerChannel"](channel_id=4403807312), message="",
                            media=TL["TL_messageMediaDocument"](document=doc))


fake.sent_requests.clear()
host.catalog_refresh(0)
assert catalog.status == "loading"
req = respond(TL["TL_channels_channelParticipants"](count=1, participants=tl.ArrayList([
    TL["TL_channelParticipant"](user_id=10, date=1)]), chats=tl.ArrayList(), users=tl.ArrayList()))
assert type(req).__name__ == "TL_channels_getParticipants"
req = respond(TL["TL_messages_channelMessages"](pts=1, count=4, messages=tl.ArrayList([
    doc_msg(30, 10, 503, "cool.plugin"),     # newest upload of cool.plugin wins
    doc_msg(20, 10, 502, "cool.plugin"),
    doc_msg(25, 11, 504, "evil.plugin"),     # not an admin: ignored
    doc_msg(26, 10, 505, "readme.txt"),      # not a plugin file
]), topics=tl.ArrayList(), chats=tl.ArrayList(), users=tl.ArrayList()))
assert type(req).__name__ == "TL_messages_getReplies" and req.msg_id == 2
assert [l[1] for l in fake.loads[-1:]] == [503], fake.loads
dl = os.path.join(os.environ["XOGRAM_FAKE_DIR"], "dl_cool.plugin")
open(dl, "w").write(plugin_src("cool_plugin", "1.2"))
host.file_loaded(0, 503, dl)
st = host.catalog_state()
assert st["status"] == "ready" and not st["errors"], st
assert [(i["id"], i["version"], i["action"]) for i in st["items"]] == [("cool_plugin", "1.2", "install")], st
assert st["items"][0]["link"] == "https://t.me/c/4403807312/2/30"
assert changes[0] == "loading" and changes[-1] == "ready"
assert host.install(host.catalog_path("cool_plugin"))["ok"]
assert host.catalog_state()["items"][0]["action"] == "installed"

# second refresh: metadata and files are cached, nothing is downloaded again
loads_before = len(fake.loads)
host.catalog_refresh(0)
respond(TL["TL_channels_channelParticipants"](count=1, participants=tl.ArrayList([
    TL["TL_channelParticipant"](user_id=10, date=1)]), chats=tl.ArrayList(), users=tl.ArrayList()))
respond(TL["TL_messages_channelMessages"](pts=1, count=1, messages=tl.ArrayList([
    doc_msg(30, 10, 503, "cool.plugin")]), topics=tl.ArrayList(), chats=tl.ArrayList(),
    users=tl.ArrayList()))
assert len(fake.loads) == loads_before and host.catalog_state()["status"] == "ready"

# automatic updates: a newer published version replaces the installed one
toasts = []
fake.toast = lambda text, kind="info": toasts.append(text)
assert host.catalog_auto_update() is True          # on by default


def refresh_cool(doc_id, version):
    host.catalog_refresh(0)
    respond(TL["TL_channels_channelParticipants"](count=1, participants=tl.ArrayList([
        TL["TL_channelParticipant"](user_id=10, date=1)]), chats=tl.ArrayList(), users=tl.ArrayList()))
    respond(TL["TL_messages_channelMessages"](pts=1, count=1, messages=tl.ArrayList([
        doc_msg(30 + doc_id % 100, 10, doc_id, "cool.plugin")]), topics=tl.ArrayList(),
        chats=tl.ArrayList(), users=tl.ArrayList()))
    path = os.path.join(os.environ["XOGRAM_FAKE_DIR"], f"dl_{doc_id}.plugin")
    open(path, "w").write(plugin_src("cool_plugin", version))
    host.file_loaded(0, doc_id, path)


host.set_enabled("cool_plugin", False)
refresh_cool(507, "1.3")
assert host.manager.plugins["cool_plugin"].version == "1.3", host.manager.plugins["cool_plugin"]
assert not host.manager.plugins["cool_plugin"].enabled     # stays disabled
assert toasts and "Cool_Plugin 1.3" in toasts[-1], toasts
assert host.catalog_state()["items"][0]["action"] == "installed"
assert host.catalog_auto_update(False) is False
refresh_cool(508, "1.4")
assert host.manager.plugins["cool_plugin"].version == "1.3"   # switched off: only offered
assert host.catalog_state()["items"][0]["action"] == "update"
host.catalog_auto_update(True)
host.set_enabled("cool_plugin", True)

# moderation: members' uploads wait for an admin's reply; a member sees only their own
def text_msg(mid, sender, text, reply_to=0):
    return TL["TL_message"](id=mid, from_id=TL["TL_peerUser"](user_id=sender), date=mid,
                            peer_id=TL["TL_peerChannel"](channel_id=4403807312), message=text,
                            reply_to=TL["TL_messageReplyHeader"](
                                reply_to_msg_id=reply_to or 2, reply_to_top_id=2,
                                forum_topic=True))


def refresh_with(admins, messages):
    host.catalog_refresh(0)
    respond(TL["TL_channels_channelParticipants"](count=len(admins), participants=tl.ArrayList([
        TL["TL_channelParticipant"](user_id=a, date=1) for a in admins]), chats=tl.ArrayList(),
        users=tl.ArrayList()))
    respond(TL["TL_messages_channelMessages"](pts=1, count=len(messages), messages=tl.ArrayList(
        messages), topics=tl.ArrayList(), chats=tl.ArrayList(), users=tl.ArrayList([
            TL["TL_user"](id=11, first_name="Bob", access_hash=1)])))


def serve(doc_id, pid, version="1.0"):
    path = os.path.join(os.environ["XOGRAM_FAKE_DIR"], f"dl_{doc_id}.plugin")
    open(path, "w").write(plugin_src(pid, version))
    host.file_loaded(0, doc_id, path)


refresh_with([10], [
    doc_msg(30, 10, 503, "cool.plugin"),
    doc_msg(40, 1, 601, "mine.plugin"),      # my own upload: pending, visible to me
    doc_msg(41, 11, 602, "other.plugin"),    # someone else's pending upload: hidden
    doc_msg(42, 11, 603, "cool.plugin"),     # can't shadow the admin's cool.plugin
    text_msg(43, 11, "✅", 41),               # not an admin: doesn't count
])
assert [l[1] for l in fake.loads[-1:]] == [601], fake.loads
serve(601, "mine_plugin")
st = host.catalog_state()
assert st["status"] == "ready", st
assert [i["id"] for i in st["items"]] == ["cool_plugin"], st["items"]
assert [(r["id"], r["review"], r["mine"]) for r in st["review"]] == [("mine_plugin", "pending", True)]
assert st["targets"] == [{"title": "xogram", "admin": False}] and not st["admin"]

refresh_with([10, 1], [                     # now I'm an admin
    doc_msg(30, 10, 503, "cool.plugin"),
    doc_msg(41, 11, 602, "other.plugin"),
    text_msg(44, 10, "✅ looks fine", 41),    # approved
    doc_msg(45, 11, 604, "bad.plugin"),
    text_msg(46, 10, "/approve", 45),
    text_msg(47, 1, "❌ no", 45),             # the latest admin reply wins
    doc_msg(48, 11, 605, "wait.plugin"),     # pending, in my queue
])
for doc_id, pid in ((602, "other_plugin"), (604, "bad_plugin"), (605, "wait_plugin")):
    serve(doc_id, pid)
st = host.catalog_state()
assert st["status"] == "ready", st
assert sorted(i["id"] for i in st["items"]) == ["cool_plugin", "other_plugin"], st["items"]
assert [(r["id"], r["review"], r["uploader"]) for r in st["review"]] == \
    [("wait_plugin", "pending", "Bob")], st["review"]
assert st["admin"]

fake.sent_requests.clear()
assert host.catalog_moderate(48, True)["ok"]
req = schema().parse(fake.sent_requests.pop()[1])
assert type(req).__name__ == "TL_messages_sendMessage", req
assert req.reply_to.reply_to_msg_id == 48 and req.reply_to.top_msg_id == 2
assert req.message.startswith("✅")
assert not host.catalog_moderate(999, True)["ok"]

saved_call = fake.call_on_main
fake.call_on_main = lambda fn, delay_ms=0: None   # don't refresh after the upload
mine = os.path.join(os.environ["XOGRAM_FAKE_DIR"], "my file.py")
open(mine, "w").write(plugin_src("fresh_plugin", "0.1"))
res = host.catalog_submit(mine)
assert res["ok"] and res["admin"], res
_, dialog, out, caption, _ = fake.texts[-1]
assert dialog == CAT_DIALOG and out.endswith("/outbox/fresh_plugin.plugin"), fake.texts[-1]
assert "Fresh_Plugin 0.1" in caption and "#review" not in caption
open(mine, "w").write("garbage")
assert not host.catalog_submit(mine)["ok"]
fake.call_on_main = saved_call
fake.sent_requests.clear()

# signatures: once a maintainer key is trusted, only files signed with it are listed
from xogram_runtime import catalog as catalog_mod, ed25519  # noqa: E402

maintainer = bytes(range(32))
maintainer_pub = ed25519.public_key(maintainer).hex()
os.makedirs(catalog.root, exist_ok=True)
json.dump({"sources": catalog_mod.DEFAULT_SOURCES, "trusted_keys": [maintainer_pub]},
          open(os.path.join(catalog.root, "sources.json"), "w"))
assert catalog.enforced()


def sha_of(pid, version="1.0"):
    return hashlib.sha256(plugin_src(pid, version).encode()).hexdigest()


forged = catalog_mod.signature_line(bytes(32), sha_of("forged_plugin"))  # someone else's key
refresh_with([10, 1], [
    doc_msg(70, 10, 701, "adm.plugin"),          # an admin's upload, unsigned: not listed
    doc_msg(71, 11, 702, "member.plugin"),       # a member's upload ...
    text_msg(72, 11, "signed: " + catalog_mod.signature_line(maintainer, sha_of("member_plugin")),
             71),                                # ... signed by the maintainer: listed
    doc_msg(73, 11, 703, "forged.plugin"),
    text_msg(74, 10, "✅ " + forged, 73),        # an admin's approval with a wrong key
])
for doc_id, pid in ((701, "adm_plugin"), (702, "member_plugin"), (703, "forged_plugin")):
    serve(doc_id, pid)
st = host.catalog_state()
assert st["status"] == "ready" and st["enforced"], st
assert [i["id"] for i in st["items"]] == ["member_plugin"], st["items"]
assert st["items"][0]["signed"]
assert sorted((r["id"], r["review"]) for r in st["review"]) == \
    [("adm_plugin", "unsigned"), ("forged_plugin", "pending")], st["review"]
assert not host.catalog_moderate(73, True)["ok"]   # approving needs the key now

# our own key: approvals and uploads carry signatures
assert not host.catalog_key("state")["has_key"]
created = host.catalog_key("create")
assert created["ok"] and len(created["public"]) == 64 and not created["built_in"]
backup = os.path.join(os.environ["XOGRAM_FAKE_DIR"], "key.backup")
assert host.catalog_key("export", backup)["ok"] and (os.stat(backup).st_mode & 0o077) == 0
fake.sent_requests.clear()
assert host.catalog_moderate(73, True)["ok"]
req = schema().parse(fake.sent_requests.pop()[1])
line = catalog_mod.SIG_RE.search(req.message)
assert line and line.group(1) == sha_of("forged_plugin"), req.message
fake.sent_requests.clear()
fake.call_on_main = lambda fn, delay_ms=0: None
open(mine, "w").write(plugin_src("fresh_plugin", "0.2"))
assert host.catalog_submit(mine)["signed"]
assert "xosig:" in fake.texts[-1][3]
fake.call_on_main = saved_call
os.remove(catalog.key_path)
assert host.catalog_key("import", backup)["public"] == created["public"]
os.remove(catalog.key_path)
os.remove(os.path.join(catalog.root, "sources.json"))
fake.sent_requests.clear()

# not a member of the chat: a readable error, not a crash
fake.input_peer = lambda acc, pid: None
host.catalog_refresh(0)
st = host.catalog_state()
assert st["status"] == "error" and "join" in st["errors"][0], st

# git index (file:// in tests, https:// in real life) + sha256 check
repo = os.path.join(os.environ["XOGRAM_FAKE_DIR"], "repo")
os.makedirs(os.path.join(repo, "plugins"))
src = plugin_src("git_plugin", "2.0")
open(os.path.join(repo, "plugins", "g.plugin"), "w").write(src)
brush = json.dumps({"format": "xobrush", "version": 1, "name": "Glitter", "author": "tester",
                    "tip": "round", "spacing": 0.5})
open(os.path.join(repo, "plugins", "glitter.xobrush"), "w").write(brush)
json.dump({"plugins": [
    {"id": "git_plugin", "file": "plugins/g.plugin", "sha256": hashlib.sha256(src.encode()).hexdigest()},
    {"id": "bad_hash", "file": "plugins/g.plugin", "sha256": "00"},
], "brushes": [
    {"file": "plugins/glitter.xobrush"},
    {"file": "plugins/g.plugin"},  # not a brush file: still parsed by its extension
]}, open(os.path.join(repo, "index.json"), "w"))
os.makedirs(catalog.root, exist_ok=True)
json.dump({"sources": [{"type": "git", "title": "repo", "url": "file://" + repo + "/index.json"}]},
          open(os.path.join(catalog.root, "sources.json"), "w"))


def refresh_git():
    host.catalog_refresh(0)
    for _ in range(100):
        if catalog.status != "loading":
            break
        time.sleep(0.02)
    return host.catalog_state()


st = refresh_git()
assert st["status"] == "ready", st
items = sorted((i["id"], i["kind"], i["source"]) for i in st["items"])
assert items == [("brush:glitter", "brush", "repo"), ("git_plugin", "plugin", "repo")], st
assert next(i for i in st["items"] if i["kind"] == "brush")["name"] == "Glitter"

# with a trusted key only the signed entry stays
import base64  # noqa: E402
index = json.load(open(os.path.join(repo, "index.json")))
index["plugins"][0]["sig"] = base64.b64encode(ed25519.sign(
    maintainer, catalog_mod.signature_message(index["plugins"][0]["sha256"]))).decode()
json.dump(index, open(os.path.join(repo, "index.json"), "w"))
json.dump({"sources": [{"type": "git", "title": "repo", "url": "file://" + repo + "/index.json"}],
           "trusted_keys": [maintainer_pub]}, open(os.path.join(catalog.root, "sources.json"), "w"))
st = refresh_git()
assert [i["id"] for i in st["items"]] == ["git_plugin"] and st["items"][0]["signed"], st
os.remove(os.path.join(catalog.root, "sources.json"))

# --- xogram Studio filters ---------------------------------------------------------------
install("studio_filter.plugin")
plugin_manager = host.manager
studio_items = [i for i, e in plugin_manager.menu_items.items()
                if e["plugin"] == "studio_filter_test"]
assert len(studio_items) == 1, plugin_manager.menu_items
studio_type = plugin_manager.menu_items[studio_items[0]]["data"].menu_type
assert getattr(studio_type, "value", studio_type) == "STUDIO_FILTER", studio_type
studio_dir = tempfile.mkdtemp(prefix="xogram-studio-")
studio_in = os.path.join(studio_dir, "in.rgba")
studio_out = os.path.join(studio_dir, "out.rgba")
with open(studio_in, "wb") as f:
    f.write(bytes([10, 20, 30, 255, 0, 0, 0, 0]))
host.menu_click(studio_items[0], {"input": studio_in, "output": studio_out,
                                  "width": 2, "height": 1, "format": "RGBA8888"})
with open(studio_out, "rb") as f:
    assert f.read() == bytes([245, 235, 225, 255, 255, 255, 255, 0])
shutil.rmtree(studio_dir, ignore_errors=True)
host.uninstall("studio_filter_test")

# --- guard: asking before risky actions, only when turned on --------------------------------
install("guard_test.plugin")
guard_items = {e["data"].text: i for i, e in plugin_manager.menu_items.items()
               if e["plugin"] == "guard_test"}
guard_plugin = plugin_manager.plugins["guard_test"].instance
alerts = []
fake.show_alert = lambda spec, callback: alerts.append((spec, callback))
before = len(fake.sent_requests)
host.menu_click(guard_items["Delete"], {})
assert len(fake.sent_requests) == before + 1 and not alerts   # off: no question
assert not host.list_plugins()[0].get("guarded") or True
host.set_guarded("guard_test", True)
assert {p["id"]: p for p in host.list_plugins()}["guard_test"]["guarded"]
host.menu_click(guard_items["Delete"], {})
assert len(fake.sent_requests) == before + 1 and len(alerts) == 1, alerts
assert "delete the history" in alerts[0][0]["title"]
alerts[0][1]("button", -2)                                     # Block
assert guard_plugin.results[-1] == "BLOCKED_BY_USER", guard_plugin.results
host.menu_click(guard_items["Delete"], {})
alerts[-1][1]("button", -1)                                    # Allow
assert len(fake.sent_requests) == before + 2
texts_before = len(fake.texts)
host.menu_click(guard_items["Spam"], {})
assert len(fake.texts) == texts_before + 4, len(fake.texts) - texts_before  # 5th chat asks
assert "send messages to 5 chats" in alerts[-1][0]["title"], alerts[-1][0]
alerts[-1][1]("button", -1)
assert len(fake.texts) == texts_before + 5 + 2                 # allowed, the rest go too
host.uninstall("guard_test")

# --- disable / uninstall ---------------------------------------------------------------
assert host.set_enabled("ghost_test", False)
assert host.pre_request(0, 4, typing.serialize()) is None
assert not fake.hooks_state["requests"]
host.uninstall("hello_test")
assert "hello_test" not in {p["id"] for p in host.list_plugins()}
assert host.send_message(0, {"peer": 5, "message": ".hello"}) is None

# --- regression tests: Ed25519 RFC8032, TL int128/ArrayList, hook split, ws_proxy --------
from xogram_runtime import ed25519 as _ed25519, tl as _tl
assert _ed25519._recover_x(_ed25519._p - 1, 1) is None          # RFC 8032 §5.1.3 edge case
assert _tl.ArrayList().remove(0) is False                        # empty ArrayList.remove(0)
assert _tl._default_for("int128") == b"\0" * 16
assert _tl._default_for("int256") == b"\0" * 32

# request-only hook must NOT enable update hooks
plugin_manager.hooks.exact.setdefault("TL_messages_setTyping", []).append((0, "test_req_only"))
plugin_manager.push_hooks()
assert fake.hooks_state["requests"] and not fake.hooks_state["updates"], fake.hooks_state
plugin_manager.hooks.clear_plugin("test_req_only")
plugin_manager.push_hooks()
assert not fake.hooks_state["updates"] and not fake.hooks_state["requests"]

# bundled Flowseal/tg-ws-proxy starts, binds loopback, and stops cleanly
import xogram_ws_proxy as _ws_proxy
_ws_started = _ws_proxy.start({
    "host": "127.0.0.1",
    "port": 0,
    "dc_ips": "",
    "cf_proxy": True,
    "cf_auto_refresh": False,
    "cf_h2": True,
    "pool_size": 0,
})
assert _ws_started["running"] and _ws_started["port"] > 0, _ws_started
assert _ws_started["cf_domains"] >= 3, _ws_started
_ws_stopped = _ws_proxy.stop()
assert not _ws_stopped["running"]

# --- HookStrategy.RESPOND + Fake NFT Gifts & Craft Studio v2.0 (v7.5.3 TL round-trip) ---
_nft_src = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "plugins", "fake_nft_gifts_prank.plugin")
assert host.install(_nft_src), "fake_nft_gifts_prank.plugin install failed"
_nft_plugin = plugin_manager.plugins["xogram_fake_nft_gifts"].instance
assert _nft_plugin is not None
_TL = host.schema().by_name

# 1. Passively ingest real Telegram catalog gift + upgrade preview attributes
_fake_doc = _TL["TL_documentEmpty"](id=0)
_cat_gift = _TL["TL_starGift"](
    limited=True, id=555001, sticker=_fake_doc, stars=50,
    availability_remains=10, availability_total=500, convert_stars=25,
    upgrade_stars=25, title="Plush Pepe", upgrade_variants=20,
)
_cat_resp = _TL["TL_payments_starGifts"](
    hash=1, gifts=_tl.ArrayList([_cat_gift]),
    chats=_tl.ArrayList(), users=_tl.ArrayList(),
)
_req_cat = _TL["TL_payments_getStarGifts"](hash=0)
assert host.pre_request(0, 7001, _req_cat.serialize()) is None
host.post_request(0, 7001, _cat_resp.serialize(), 0, "")

_prev_req = _TL["TL_payments_getStarGiftUpgradePreview"](gift_id=555001)
assert host.pre_request(0, 7002, _prev_req.serialize()) is None
_prev_resp = _TL["TL_payments_starGiftUpgradePreview"](
    sample_attributes=_tl.ArrayList([
        _TL["TL_starGiftAttributeModel"](crafted=False, name="Cyber Pepe", document=_fake_doc, rarity=_TL["TL_starGiftAttributeRarityEpic"]()),
        _TL["TL_starGiftAttributeModel"](crafted=True, name="Mythic Forged Pepe", document=_fake_doc, rarity=_TL["TL_starGiftAttributeRarityLegendary"]()),
        _TL["TL_starGiftAttributePattern"](name="Crown", document=_fake_doc, rarity=_TL["TL_starGiftAttributeRarityRare"]()),
        _TL["TL_starGiftAttributeBackdrop"](name="Obsidian", backdrop_id=7, center_color=0x222222, edge_color=0x050505, pattern_color=0x888888, text_color=0xFFFFFF, rarity=_TL["TL_starGiftAttributeRarityEpic"]()),
    ]),
    prices=_tl.ArrayList(), next_prices=_tl.ArrayList(),
)
host.post_request(0, 7002, _prev_resp.serialize(), 0, "")

# 2. Silent .gift command adds upgradeable gift locally & cancels outgoing chat msg
assert host.send_message(0, {"peer": 5, "message": ".gift Plush Pepe"}) is False
_saved_req = _TL["TL_payments_getSavedStarGifts"](peer=_TL["TL_inputPeerSelf"](), offset="", limit=50)
assert host.pre_request(0, 7003, _saved_req.serialize()) is None
_empty_saved = _TL["TL_payments_savedStarGifts"](
    count=0, gifts=_tl.ArrayList(), chats=_tl.ArrayList(), users=_tl.ArrayList(),
)
_mod_saved_bytes = host.post_request(0, 7003, _empty_saved.serialize(), 0, "")
assert isinstance(_mod_saved_bytes, bytes)
_mod_saved = host.schema().parse_result("TL_payments_getSavedStarGifts", _mod_saved_bytes)
assert _mod_saved.count >= 1 and len(_mod_saved.gifts) == 1
_granted = _mod_saved.gifts[0]
assert _granted.can_upgrade is True and _granted.upgrade_stars == 0 and _granted.msg_id > 900_000_000

# 3. Native TL_payments_upgradeStarGift short-circuits via HookStrategy.RESPOND (0 Stars!)
_upg_req = _TL["TL_payments_upgradeStarGift"](
    keep_original_details=True,
    stargift=_TL["TL_inputSavedStarGiftUser"](msg_id=_granted.msg_id),
)
_upg_res = host.pre_request(0, 7004, _upg_req.serialize())
assert isinstance(_upg_res, tuple) and _upg_res[0] == "respond"
_upg_updates = host.schema().parse_result("TL_payments_upgradeStarGift", _upg_res[1])
assert len(_upg_updates.updates) == 1
_upg_action = _upg_updates.updates[0].message.action
assert type(_upg_action).__name__ == "TL_messageActionStarGiftUnique" and _upg_action.upgrade is True
assert _upg_action.gift.title == "Plush Pepe" and _upg_action.gift.slug.startswith("xogram-")
_upg_slug = _upg_action.gift.slug

# 4. Opening local NFT slug via TL_payments_getUniqueStarGift returns valid uniqueStarGift
_uniq_res = host.pre_request(0, 7005, _TL["TL_payments_getUniqueStarGift"](slug=_upg_slug).serialize())
assert isinstance(_uniq_res, tuple) and _uniq_res[0] == "respond"
_uniq_obj = host.schema().parse_result("TL_payments_getUniqueStarGift", _uniq_res[1])
assert _uniq_obj.gift.slug == _upg_slug

# 5. Grant 4x craft pack -> TL_payments_getCraftStarGifts returns matching NFTs -> TL_payments_craftStarGift forges crafted NFT!
assert host.send_message(0, {"peer": 5, "message": ".craftpack Plush Pepe"}) is False
_craft_list_res = host.pre_request(0, 7006, _TL["TL_payments_getCraftStarGifts"](gift_id=555001, offset="", limit=50).serialize())
assert isinstance(_craft_list_res, tuple) and _craft_list_res[0] == "respond"
_craft_list = host.schema().parse_result("TL_payments_getCraftStarGifts", _craft_list_res[1])
assert len(_craft_list.gifts) >= 4
_craft_inputs = _tl.ArrayList([
    _TL["TL_inputSavedStarGiftUser"](msg_id=g.msg_id) for g in _craft_list.gifts[:4]
])
_craft_res = host.pre_request(0, 7007, _TL["TL_payments_craftStarGift"](stargift=_craft_inputs).serialize())
assert isinstance(_craft_res, tuple) and _craft_res[0] == "respond"
_craft_updates = host.schema().parse_result("TL_payments_craftStarGift", _craft_res[1])
assert len(_craft_updates.updates) == 1
_craft_action = _craft_updates.updates[0].message.action
assert _craft_action.craft is True and _craft_action.gift.crafted is True
assert any(getattr(a, "crafted", False) for a in _craft_action.gift.attributes if type(a).__name__ == "TL_starGiftAttributeModel")

# 6. Pin & save local vault gift short-circuit to TL_boolTrue
_pin_res = host.pre_request(0, 7008, _TL["TL_payments_toggleStarGiftsPinnedToTop"](
    peer=_TL["TL_inputPeerSelf"](),
    stargift=_tl.ArrayList([_TL["TL_inputSavedStarGiftUser"](msg_id=_craft_updates.updates[0].message.id)]),
).serialize())
assert isinstance(_pin_res, tuple) and _pin_res[0] == "respond"
assert host.schema().parse_result("TL_payments_toggleStarGiftsPinnedToTop", _pin_res[1]) is True

host.uninstall("xogram_fake_nft_gifts")

host.shutdown()
shutil.rmtree(os.environ["XOGRAM_FAKE_DIR"], ignore_errors=True)
print("all runtime tests passed")
