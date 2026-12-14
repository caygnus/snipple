package com.caygnus.snipple.collection

object OutcomeText {
    fun row(item: OutcomeItem): String =
        if (item.quantities.isEmpty()) item.name else "${item.name} — ${item.quantities.joinToString(", ")}"

    fun shoppingList(outcome: FolderOutcome): String = outcome.items.joinToString("\n") { "- ${row(it)}" }

    fun places(outcome: FolderOutcome): String =
        outcome.items.withIndex().joinToString("\n") { (index, item) ->
            "${index + 1}. ${listOfNotNull(item.name, item.address).joinToString(", ")}"
        }
}
