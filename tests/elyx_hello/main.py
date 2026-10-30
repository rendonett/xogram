from base_plugin import BasePlugin, HookResult, HookStrategy
from elyx import assets, strings, settings
from helpers import shout
from .util import VALUE


class ElyxHello(BasePlugin):
    def on_plugin_load(self):
        self.add_on_send_message_hook()

    def on_send_message_hook(self, account, params):
        if params.message != ".elyx":
            return HookResult()
        suffix = assets.config.content()["suffix"]
        settings["count"] = (settings.get("count") or 0) + 1
        params.message = shout(strings("greeting", name="elyx")) + suffix + str(VALUE)
        return HookResult(strategy=HookStrategy.MODIFY, params=params)
