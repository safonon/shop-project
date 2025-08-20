const info_block = document.getElementById("product-info");
const form_group = document.getElementById("productForm");

const edit_btn = document.getElementById("edit-btn");
const delete_btn = document.getElementById("delete-btn");
const wish_list_btn = document.getElementById("wish-list-btn");
const cart_btn = document.getElementById("cart_btn");
const comprassion_btn = document.getElementById("comprassion_btn");

const parts = window.location.href.split("/");
const id = parts[parts.length - 1];
const category = parts[parts.length - 2]

if (edit_btn) {
    edit_btn.addEventListener('click', function () {
        event.preventDefault();
        info_block.style.display = 'none';
        form_group.style.display = 'block';
        edit_btn.style.display = 'none';
        delete_btn.style.display = 'none';
    })
}

if (delete_btn) {
    delete_btn.addEventListener('click', function () {
        event.preventDefault();
        fetch(`/admin/panel/products/${category}/delete/${id}`, {
                method: 'DELETE',
            })
            .then((response) => {
                if (response.redirected) {
                    window.location.href = response.url;
                } else {
                    response.json();
                }
            })
            .then(data => {
                console.log(`${category} deleted successfully`);
            })
            .catch(error => {
                console.error(error);
            });
    })
}

if (comprassion_btn) {
    comprassion_btn.addEventListener("click", function () {
        event.preventDefault();
        fetch(`/user/comparison/add/${id}`, {
                method: 'POST',
            })
            .then((response) => {
                if (response.redirected) {
                    window.location.href = response.url;
                } else {
                    response.json();
                }
            })
            .then(data => {
                console.log('Add to comparison successfully');
            })
            .catch(error => {
                console.error(error);
            });
    })
}

if (wish_list_btn) {
    wish_list_btn.addEventListener("click", function () {
        event.preventDefault();
        fetch(`/user/wish-list/add/${id}`, {
                method: 'POST',
            })
            .then((response) => {
                if (response.redirected) {
                    window.location.href = response.url;
                } else {
                    response.json();
                }
            })
            .then(data => {
                console.log('Add to wish list successfully');
            })
            .catch(error => {
                console.error(error);
            });
    })
}

if (cart_btn) {
    cart_btn.addEventListener("click", function () {
        event.preventDefault();
        fetch(`/user/cart/add/${id}`, {
                method: 'POST',
            })
            .then((response) => {
                if (response.redirected) {
                    window.location.href = response.url;
                } else {
                    response.json();
                }
            })
            .then(data => {
                console.log('Add to cart successfully');
            })
            .catch(error => {
                console.error(error);
            });
    })
}

const form = document.getElementById('productForm')
if (form) {
    form.addEventListener('submit', function (event) {
        event.preventDefault();

        const formData = new FormData(form);
        const productData = {};
        for (let [key, value] of formData.entries()) {
            productData[key] = value;
            if (key === "price") {
                break;
            }
        }

        const jsonData = {};
        jsonData['product'] = productData;

        let count = 0;
        for (let [key, value] of formData.entries()) {
            if (count < 7) {
                count++;
                continue;
            }
            jsonData[key] = value;
        }

     fetch(`/admin/panel/products/${category}/edit/${id}`, {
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
                console.log(data);
            })
            .catch(error => {
                console.error('Error:', error);
            });

    });
}

const commentForm = document.getElementById('commentForm');
if (commentForm) {
    commentForm.addEventListener('submit', function (event) {
        event.preventDefault(); // Prevent form submission

        const jsonData = {};
        const message = document.getElementById('message').value;

        jsonData['message'] = message;

        // Send the POST request using fetch
        fetch(`/user/comment/add/${id}`, {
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
                    return response.json();
                }
            })
            .then((data) => {
                // Handle the parsed JSON data here
                console.log(data);
            })
            .catch(error => {
                // Handle any errors that occurred during the fetch request
                console.error('Error:', error);
            });
    })
}

const liElements = document.querySelectorAll("#scores li");
if (liElements) {
    liElements.forEach(li => {
        li.addEventListener("click", function () {
            const rating = parseInt(this.textContent);

            // Perform the PATCH request using fetch
            fetch(`/user/product/rating/${id}`, {
                    method: "PATCH",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    body: JSON.stringify({
                        rating: rating
                    })
                })
                .then((response) => {
                    if (response.redirected) {
                        window.location.href = response.url;
                    } else {
                        return response.json();
                    }
                })
                .then((data) => {
                    // Handle the parsed JSON data here
                    console.log(data);
                })
                .catch(error => {
                    // Handle any errors that occurred during the fetch request
                    console.error('Error:', error);
                });
        });
    });
}
