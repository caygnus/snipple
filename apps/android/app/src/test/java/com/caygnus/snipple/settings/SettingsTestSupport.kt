package com.caygnus.snipple.settings

import com.caygnus.snipple.cleanup.json

internal fun meJson(timezone: String = "UTC", saves: Int = 12, audioSeconds: Int = 61, asks: Int = 3, limitSaves: Int = 100, limitAudio: Int = 3600, limitAsks: Int = -1) =
    """{"id":"u1","email":"sam@example.com","timezone":"$timezone","digest":{"enabled":true,"day":0,"hour":9},""" +
        """"usage":{"month":"2026-12","saves":$saves,"audio_seconds":$audioSeconds,"asks":$asks,"ai_tokens":0,""" +
        """"limits":{"saves":$limitSaves,"audio_seconds":$limitAudio,"asks":$limitAsks}},"telegram_linked":false,"share_usage_data":false,"auto_file":true}"""

internal fun meReply(timezone: String = "UTC") = json(meJson(timezone))
