(function () {
    if (request.body.username.indexOf("demo") >= 0) {
        return {
            code: 200,
            body: {
                token: request.body.username + "--token-generate-by-javascript-timestamp-" + Math.ceil(new Date().getTime() / 1000),
            },
        }
    } else {
        return {
            code: 400,
            body: {
                message: "username or password is not right ",
            },
        }
    }
})()