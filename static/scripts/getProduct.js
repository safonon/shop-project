const url = new URL(window.location.href);
// Get the search parameters from the URL
const searchParams = url.searchParams;

let category = searchParams.get('category');
let limit = 10;
let offset = 0;
let sortField;
let sortOrder;
let searchField;

let productsContainer = document.getElementById('products-container');
let sort_price_lower_btn = document.getElementById('sort-price-lower');
let sort_price_higher_btn = document.getElementById('sort-price-higher');
let sort_newest_btn = document.getElementById('sort-newest');
let sort_rating = document.getElementById('sort-rating');
let search_form = document.getElementById('searchForm');

sort_price_lower_btn.addEventListener('click', function(event) {
    deleteProducts(productsContainer);
    limit = 10;
    offset = 0;
    sortField = "price";
    sortOrder = "DESC";
    fetchData();
})

sort_price_higher_btn.addEventListener('click', function(event) {
    deleteProducts(productsContainer);
    limit = 10;
    offset = 0;
    sortField = "price";
    sortOrder = "ASC";
    fetchData();
})

sort_newest_btn.addEventListener('click', function(event) {
    deleteProducts(productsContainer);
    limit = 10;
    offset = 0;
    sortField = "id";
    sortOrder = "DESC";
    fetchData();
})

sort_rating.addEventListener('click', function(event) {
    deleteProducts(productsContainer);
    limit = 10;
    offset = 0;
    sortField = "rating";
    sortOrder = "DESC";
    fetchData();
})

search_form.addEventListener('submit', function(event) {
    event.preventDefault(); // Prevent form submission
    deleteProducts(productsContainer);

    const formData = new FormData(searchForm);
    searchField = formData.get('query');
    
    
    fetchData();
})

function fetchData() {
    const params = new URLSearchParams();

    if (category) {
        params.append("category", category);
    }
    if (limit) {
        params.append("limit", limit);
    }
    if (offset) {
        params.append("offset", offset);
    }
    if (sortField) {
        params.append("sortField", sortField);
    }
    if (sortOrder) {
        params.append("sortOrder", sortOrder);
    }
    if (searchField) {
        params.append("searchField", searchField);
    }

    const searchString = `/products/search?${params.toString()}`;

    fetch(searchString)
        .then(response => response.text())
        .then(data => {
            generateProducts(JSON.parse(data));
        })
        .catch(error => {
            console.error(error);
        });
}

function deleteProducts(divElement) {
    while (divElement.firstChild) {
        divElement.removeChild(divElement.firstChild);
    }

}

function generateProducts(data) {
    console.log(data)
    data.forEach(function (product) {
        let productDiv = document.createElement('div');
        productDiv.classList.add('product');

        let image = document.createElement('img');
        image.src = '/' + product.image;
        productDiv.appendChild(image);

        let link = document.createElement('a');
        link.href = '/products/' + product.Category.category_name + '/' + product.ID;
        let productName = document.createElement('h2');
        productName.textContent = product.product_name;
        link.appendChild(productName);
        productDiv.appendChild(link);

        let productInfo = document.createElement('div');
        productInfo.classList.add('product-info');

        let rating = document.createElement('h3');
        rating.textContent = 'Оценка: ' + product.rating;
        productInfo.appendChild(rating);

        let ratingCount = document.createElement('h3');
        ratingCount.textContent = 'Количество оценок: ' + product.rating_count;
        productInfo.appendChild(ratingCount);

        let price = document.createElement('h3');
        price.textContent = 'Цена: ' + product.price;
        productInfo.appendChild(price);

        productDiv.appendChild(productInfo);

        productsContainer.appendChild(productDiv);

        let hr = document.createElement('hr');
        productsContainer.appendChild(hr);
    });
}

function isPageScrolledToBottom() {
    const scrollTop = document.documentElement.scrollTop || document.body.scrollTop;
    const windowHeight = window.innerHeight;
    const documentHeight = document.documentElement.scrollHeight;
    return scrollTop + windowHeight >= documentHeight;
}

// Function to handle the scroll event
function handleScroll() {
    if (isPageScrolledToBottom()) {
        offset += limit;
        fetchData();
    }
}

// Add scroll event listener
window.addEventListener('scroll', handleScroll);
