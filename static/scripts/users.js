const edit_btn = document.getElementById("edit");
const info_block = document.getElementById("info-block")
const form_block = document.getElementById("form-block")

if (edit_btn) {
    edit_btn.addEventListener('click', function () {
        event.preventDefault();
        info_block.style.display = 'none';
        form_block.style.display = 'block';
        edit_btn.style.display = 'none';
    })
}

const form = document.getElementById('profile_form')
form.addEventListener('submit', function (event) {
    event.preventDefault();

    const formData = new FormData(form);
    const jsonData = {};

    for (let [key, value] of formData.entries()) {
        jsonData[key] = value;
    }

    fetch("/user/profile/edit", {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(jsonData),
        })
        .then((response) => {
            if (response.redirected) {
                window.location.href = response.url;
            } else {
                response.json();
            }
        })
        .then(data => {
            console.log(data)
        }).
    catch(error => {
        console.error('Error: ', error)
    })

    info_block.style.display = 'block';
    form_block.style.display = 'none';
    edit_btn.style.display = 'block';
})
