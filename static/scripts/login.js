const form = document.getElementById('login');
const incorrect = document.getElementById('incorrect');

form.addEventListener('submit', function (event) {
    event.preventDefault();
    
    const formData = new FormData(form);
    const jsonData = {};

    for (let [key, value] of formData.entries()) {
        jsonData[key] = value;
    }

    fetch("/user/login ", {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(jsonData),
        })
        .then((response) => {
            if (response.redirected) {
                window.location.href = response.url;
            } else if (response.status === 404) {
                incorrect.innerText = "Пользователь не существует"
            } else if (response.status === 401) {
                incorrect.innerText = "Неверный пароль"
            } else {
                return response.json();
            }
        })
        .then(data => {
            console.log(data)
        })
        .catch(error => {
            console.error('Error: ', error);
        });
});
