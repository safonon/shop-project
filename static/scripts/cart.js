const deleteButtons = document.querySelectorAll('.delete-button');
deleteButtons.forEach(button => {
    button.addEventListener('click', () => {
        const id = button.getAttribute('data-id');
        deleteProduct(id);
    });
});


function deleteProduct(id) {
    // Send a fetch request to delete the product with the specified ID
    fetch(`/user/cart/delete/${id}`, {
            method: 'DELETE',
        })
        .then(response => {
            if (response.redirected) {
                window.location.href = response.url;
            } else {
                console.error('Failed to delete the product.');
            }
        })
        .catch(error => {
            // Handle any network or other errors
            console.error('Error:', error);
        });
}

function updateQuantity(productId, quantity) {
    // Make a PATCH request to update the quantity
    fetch(`/user/cart/patch/${productId}?quantity=${quantity}`, {
            method: 'PATCH',
        })
        .then(response => {
            if (response.redirected) {
                window.location.href = response.url;
            } else {
                console.error('Failed to patch the product.');
            }
        })
        .then(data => {
            console.log(data)
        })
        .catch(error => {
            console.error('Error:', error);
        });
}


const incButtons = document.querySelectorAll('.inc-button');
const decButtons = document.querySelectorAll('.dec-button');

for (let i = 0; i < decButtons.length; ++i) {
    const node = decButtons[i];

    let quantityEl = parseInt(node.parentNode.querySelectorAll(".quantity")[0].innerText);
    let stockEl = parseInt(node.parentNode.querySelectorAll(".stock")[0].innerText);
    
    if (quantityEl === 1) {
        node.disabled = true;
    } else {
        node.disabled = false;
    }

}

for (let i = 0; i < incButtons.length; ++i) {
    const node = incButtons[i];

    let quantityEl = parseInt(node.parentNode.querySelectorAll(".quantity")[0].innerText);
    let stockEl = parseInt(node.parentNode.querySelectorAll(".stock")[0].innerText);
    
    if (quantityEl === stockEl) {
        node.disabled = true;
    } else {
        node.disabled = false;
    }

}


incButtons.forEach(button => {
    button.addEventListener('click', () => {
        let quantityEl = parseInt(button.parentNode.querySelectorAll(".quantity")[0].innerText);
        updateQuantity(button.getAttribute('data-id'), quantityEl + 1);

    });
});

decButtons.forEach(button => {
    button.addEventListener('click', () => {
        let quantityEl = parseInt(button.parentNode.querySelectorAll(".quantity")[0].innerText);
        updateQuantity(button.getAttribute('data-id'), quantityEl - 1);
    });
});
