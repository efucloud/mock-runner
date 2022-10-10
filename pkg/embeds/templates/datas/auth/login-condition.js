(function () {
    if (request.body.username.indexOf("demo") >= 0) {
        return true
    } else {
        return false
    }
})()