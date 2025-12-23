const API_URL = "http://localhost:3000";

function saveToken(token) {
    localStorage.setItem("jwt_token", token);
}

function getToken() {
    return localStorage.getItem("jwt_token");
}


function apiRequest(url, method, data = null) {
    return $.ajax({
        url: API_URL + url,
        method: method,
        contentType: "application/json",
        data: data ? JSON.stringify(data) : null,
        headers: {
            "Authorization": "Bearer " + getToken() 
        },
        error: function(xhr) {
            let msg = xhr.responseJSON ? xhr.responseJSON.message : "Terjadi kesalahan server";
            Swal.fire("Error", msg, "error");
            
            if (xhr.status === 401) {
                window.location.href = "login.html";
            }
        }
    });
}