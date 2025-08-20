const url = new URL(window.location.href);
const urlArray = url.toString().split("/");
const category = urlArray[urlArray.length - 2]

const form = document.getElementById('productForm')
form.addEventListener('submit', async function (event) {
    event.preventDefault();

    let data = await getFormData(form)

    fetch(`/admin/panel/products/${category}/add`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: data,
        })
        .then((response) => {
                if (response.redirected) {
                    window.location.href = response.url;
                } else {
                    response.json();
                }
            })
        .then(data => {
            console.log(data);
        })
        .catch(error => {
            console.error('Error:', error);
        });

});
