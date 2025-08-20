let form = document.getElementById("profile_form");
let order_btn = document.getElementById("order");

order_btn.addEventListener('click', (event) => {
    event.preventDefault();

    const formData = new FormData(form);
    const jsonData = {};

    for (let [key, value] of formData.entries()) {
        jsonData[key] = value;
    }

    console.log(JSON.stringify(jsonData));

    // Make a POST request
    fetch(`/user/order/add`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(jsonData)
        })
        .then((response) => {
            if (response.redirected) {
                window.location.href = response.url;
            } else {
                response.json();
            }
        })
        .then(data => {
            // Handle the response data
            console.log(data);
        })
        .catch(error => {
            console.error('Error:', error);
        });
});
