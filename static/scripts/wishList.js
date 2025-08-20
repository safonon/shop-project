const deleteButtons = document.querySelectorAll('.delete-button');
    deleteButtons.forEach(button => {
        button.addEventListener('click', () => {
            const id = button.getAttribute('data-id');
            deleteProduct(id);
        });
    });


function deleteProduct(id) {
    // Send a fetch request to delete the product with the specified ID
    fetch(`/user/wish-list/delete/${id}`, {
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
