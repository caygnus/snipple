package com.caygnus.snipple.ask

object AskOffer {
    private const val MAX_LENGTH = 500
    private val QUESTION_WORDS = setOf("which", "what", "where", "when", "who", "how", "why", "can", "did", "do", "does", "is", "are")
    private val WHITESPACE = Regex("\\s+")

    fun isQuestion(q: String): Boolean {
        val text = q.trim()
        if (text.isEmpty() || text.length > MAX_LENGTH) return false
        return text.endsWith("?") || text.split(WHITESPACE, limit = 2).first().lowercase() in QUESTION_WORDS
    }
}
