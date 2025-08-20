// function validateForm() {
//     let password = document.getElementById("password").value;
//     let confirmPassword = document.getElementById("confirm-password").value;
//     let confirmPasswordError = document.getElementById("confirm-password-error");

//     if (password !== confirmPassword) {
//         confirmPasswordError.innerHTML = "Пароли не совпадают.";
//         confirmPasswordError.style.display = "block";
//         document.getElementById("confirm-password").classList.add("error");
//         return false;
//     } else {
//         confirmPasswordError.innerHTML = "";
//         confirmPasswordError.style.display = "none";
//         document.getElementById("confirm-password").classList.remove("error");
//     }

//     return true;
// }

// const form = document.getElementById('signup-form')
// form.addEventListener('submit', function (event) {
//     event.preventDefault();

//     if (validateForm()) {
//         const formData = new FormData(form);
//         const jsonData = {};

//         for (let [key, value] of formData.entries()) {
//             if (key !== 'confirm-password')
//                 jsonData[key] = value;
//         }

//         fetch("/user/signup", {
//                 method: 'POST',
//                 headers: {
//                     'Content-Type': 'application/json',
//                 },
//                 body: JSON.stringify(jsonData),
//             })
//             .then((response) => {
//                 if (response.redirected) {
//                     window.location.href = response.url;
//                 } else {
//                     response.json();
//                 }
//             })
//             .then(data => {
//                 console.log(data)
//             }).catch(error => {
//                 console.error('Error: ', error)
//             })
//     }
// })

function validateForm() {
    console.log('[Validation] Starting form validation...');
    let password = document.getElementById("password").value;
    let confirmPassword = document.getElementById("confirm-password").value;
    let confirmPasswordError = document.getElementById("confirm-password-error");

    if (password !== confirmPassword) {
        console.log('[Validation] Error: Passwords do not match');
        confirmPasswordError.innerHTML = "Пароли не совпадают.";
        confirmPasswordError.style.display = "block";
        document.getElementById("confirm-password").classList.add("error");
        return false;
    } else {
        console.log('[Validation] Passwords match');
        confirmPasswordError.innerHTML = "";
        confirmPasswordError.style.display = "none";
        document.getElementById("confirm-password").classList.remove("error");
    }

    return true;
}

const form = document.getElementById('signup-form');
form.addEventListener('submit', function (event) {
    event.preventDefault();
    console.log('[Form] Form submission started');

    if (validateForm()) {
        const formData = new FormData(form);
        const jsonData = {};

        // Логируем все данные формы
        console.log('[Form] FormData entries:');
        for (let [key, value] of formData.entries()) {
            console.log(`  ${key}: ${value}`);
            if (key !== 'confirm-password') {
                jsonData[key] = value;
            }
        }

        // Логируем данные, которые будут отправлены
        console.log('[API] Data to be sent:', jsonData);
        console.log('[API] Sending request to /user/signup');

        fetch("/user/signup", {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(jsonData),
        })
        .then(async (response) => {
            console.log('[API] Response received', {
                status: response.status,
                redirected: response.redirected,
                ok: response.ok
            });

            // Логируем заголовки ответа
            console.log('[API] Response headers:', [...response.headers.entries()]);

            if (response.redirected) {
                console.log('[API] Redirect detected to:', response.url);
                window.location.href = response.url;
            } else if (!response.ok) {
                // Пытаемся прочитать тело ответа для ошибки
                let errorBody;
                try {
                    errorBody = await response.clone().json();
                    console.log('[API] Error response body:', errorBody);
                } catch (e) {
                    errorBody = await response.clone().text();
                    console.log('[API] Error response text:', errorBody);
                }
                throw new Error(errorBody.message || `Server responded with status ${response.status}`);
            } else {
                const data = await response.json();
                console.log('[API] Success response:', data);
                return data;
            }
        })
        .then(data => {
            if (data) {
                console.log('[App] Registration successful:', data);
                // Здесь можно добавить перенаправление или сообщение об успехе
            }
        })
        .catch(error => {
            console.error('[App] Registration error:', {
                message: error.message,
                stack: error.stack
            });
            // Показываем ошибку пользователю
            alert(error.message || 'Произошла ошибка при регистрации');
        });
    } else {
        console.log('[Form] Validation failed - stopping submission');
    }
});