// function getBase64(file) {
//     return new Promise((resolve, reject) => {
//         let reader = new FileReader();
//         reader.onload = function () {
//             resolve(reader.result);
//         };
//         reader.onerror = function (error) {
//             reject(error);
//         };
//         reader.readAsDataURL(file);
//     });
// }

// async function getFormData(form) {
    
//     const jsonData = {};
//     const productData = {};
//     for (let element of form.elements) {
//         const key = element.name;
//         const value = element.value;
//         if (element.type === 'file') {
//             const file = element.files[0];
//             const data = await getBase64(file);
//             productData[key] = data;
//         } else {
//             productData[key] = value;
//         }

//         if (key === "image") {
//             break;
//         }
//     }
    
//     jsonData["Product"] = productData;

//     let count = 0;
//     for (let element of form.elements) {
//         if (count < 7) {
//             count++;
//             continue;
//         }

//         const key = element.name;
//         const value = element.value;
//         if (element.type === 'file') {
//             const file = element.files[0];
//             const data = await getBase64(file);
//             jsonData[key] = data;
//         } else {
//             jsonData[key] = value;
//         }
//     }

//     console.log(JSON.stringify(jsonData))
//     return JSON.stringify(jsonData);
// }


function getBase64(file) {
    return new Promise((resolve, reject) => {
        if (!file || !(file instanceof Blob)) {
            resolve(null); // Возвращаем null для отсутствующего файла
            return;
        }

        const reader = new FileReader();
        reader.onload = () => resolve(reader.result);
        reader.onerror = (error) => reject(error);
        reader.readAsDataURL(file);
    });
}

async function getFormData(form) {
    const formData = {};
    const productData = {};
    
    // Обрабатываем все элементы формы
    for (let element of form.elements) {
        if (!element.name) continue; // Пропускаем элементы без имени
        
        const key = element.name;
        
        // Обработка разных типов полей
        switch (element.type) {
            case 'file':
                if (element.files && element.files[0]) {
                    productData[key] = await getBase64(element.files[0]);
                } else {
                    productData[key] = null; // Или значение по умолчанию
                }
                break;
                
            case 'number':
                productData[key] = Number(element.value);
                break;
                
            case 'checkbox':
                productData[key] = element.checked;
                break;
                
            default:
                productData[key] = element.value;
        }
    }
    
    // Получаем категорию из URL
    const url = new URL(window.location.href);
    const urlParts = url.pathname.split('/').filter(part => part !== '');
    const category = urlParts[urlParts.length - 1];
    
    // Формируем итоговый объект
    const result = {
        Product: productData,
        category: category
    };
    
    console.log('Формируемые данные:', result);
    return JSON.stringify(result);
}