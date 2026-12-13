package com.caygnus.snipple.api

class ApiError(val status: Int, val code: String?, message: String) : Exception(message)
