function generateCode(datas, scrollContainerID, titles, title) {
    const scrollContainer = document.getElementById(scrollContainerID)
    scrollContainer.style.setProperty('display', 'block', 'important');

    {
        const sectorDiv = document.createElement('div');
        sectorDiv.classList.add('sector');
        sectorDiv.classList.add('first');

        const h2 = document.createElement('h2');
        title.textContent = title;
        sectorDiv.appendChild(h2);

        titles.forEach(title => {
            const p = document.createElement('p');
            p.textContent = title;
            sectorDiv.appendChild(p);
        })
        scrollContainer.appendChild(sectorDiv);
    }


    datas.forEach(data => {
        const sectorDiv = document.createElement('div');
        sectorDiv.classList.add('sector');

        const image = document.createElement('img')
        image.src = "/" + data.Product.image.replace(/ /g, '%20');
        sectorDiv.appendChild(image);

        const button = document.createElement('button');
        button.innerHTML = "&times;";
        button.classList.add('close-button');
        button.addEventListener('click', (event) => {
            fetch(`/user/comparison/delete/${data.Product.ID}`, {
                    method: 'DELETE',
                })
                .then(response => {
                    if (response.redirected) {
                        window.location.href = response.url;
                    } else {
                        console.error('Failed to delete the product from comparison.');
                    }
                })
                .catch(error => {
                    // Handle any network or other errors
                    console.error('Error:', error);
                });

        })
        sectorDiv.appendChild(button);

        const title = document.createElement('p');
        title.textContent = data.Product.product_name;
        sectorDiv.appendChild(title);

        const price = document.createElement('p');
        price.textContent = data.Product.price;
        sectorDiv.appendChild(price);

        if (scrollContainerID === "CPU") {
            const socket = document.createElement('p');
            socket.textContent = data.socket;
            sectorDiv.appendChild(socket);

            const core_count = document.createElement('p');
            core_count.textContent = data.core_count;
            sectorDiv.appendChild(core_count);

            const thread_count = document.createElement('p');
            thread_count.textContent = data.thread_count;
            sectorDiv.appendChild(thread_count);

            const base_clock = document.createElement('p');
            base_clock.textContent = data.base_clock + " (MHz)";
            sectorDiv.appendChild(base_clock);

            const boost_clock = document.createElement('p');
            boost_clock.textContent = data.boost_clock + " (MHz)";
            sectorDiv.appendChild(boost_clock);

            const cache_size = document.createElement('p');
            cache_size.textContent = data.cache_size + " (MB)";
            sectorDiv.appendChild(cache_size);

            const power_consumption = document.createElement('p');
            power_consumption.textContent = data.power_consumption + " (W)";
            sectorDiv.appendChild(power_consumption);
        } else if (scrollContainerID === "GPU") {
            const core_clock = document.createElement('p');
            core_clock.textContent = data.core_clock + " (MHz)";
            sectorDiv.appendChild(core_clock);

            const boost_clock = document.createElement('p');
            boost_clock.textContent = data.boost_clock + " (MHz)";
            sectorDiv.appendChild(boost_clock);

            const memory_type = document.createElement('p');
            memory_type.textContent = data.memory_type;
            sectorDiv.appendChild(memory_type);

            const memory_size = document.createElement('p');
            memory_size.textContent = data.memory_size + " (GB)";
            sectorDiv.appendChild(memory_size);

            const power_consumption = document.createElement('p');
            power_consumption.textContent = data.power_consumption + " (W)";
            sectorDiv.appendChild(power_consumption);

            const input_interface = document.createElement('p');
            input_interface.textContent = data.input_interface;
            sectorDiv.appendChild(input_interface);

            const cooling_system = document.createElement('p');
            cooling_system.textContent = data.cooling_system;
            sectorDiv.appendChild(cooling_system);

            const output_ports = document.createElement('p');
            output_ports.textContent = data.output_ports;
            sectorDiv.appendChild(output_ports);

            const monitors = document.createElement('p');
            monitors.textContent = data.monitors;
            sectorDiv.appendChild(monitors);
        } else if (scrollContainerID === "RAM") {
            const capacity = document.createElement('p');
            capacity.textContent = data.capacity + " (GB)";
            sectorDiv.appendChild(capacity);

            const speed = document.createElement('p');
            speed.textContent = data.speed + " (MB/s)";
            sectorDiv.appendChild(speed);

            const memory_type = document.createElement('p');
            memory_type.textContent = data.memory_type;
            sectorDiv.appendChild(memory_type);

            const cas_latency = document.createElement('p');
            cas_latency.textContent = data.cas_latency + " (ms)";
            sectorDiv.appendChild(cas_latency);

            const voltage = document.createElement('p');
            voltage.textContent = data.voltage + " (V)";
            sectorDiv.appendChild(voltage);

            const heat_spreader = document.createElement('p');
            heat_spreader.textContent = data.heat_spreader;
            sectorDiv.appendChild(heat_spreader);
        } else if (scrollContainerID === "SSD") {
            const capacity = document.createElement('p');
            capacity.textContent = data.capacity + " (TB)";
            sectorDiv.appendChild(capacity);

            const input_interface = document.createElement('p');
            input_interface.textContent = data.input_interface;
            sectorDiv.appendChild(input_interface);

            const form_factor = document.createElement('p');
            form_factor.textContent = data.form_factor;
            sectorDiv.appendChild(form_factor);

            const read_speed = document.createElement('p');
            read_speed.textContent = data.read_speed + " (MB/s)";
            sectorDiv.appendChild(read_speed);

            const write_speed = document.createElement('p');
            write_speed.textContent = data.write_speed + " (MB/s)";
            sectorDiv.appendChild(write_speed);

            const endurance = document.createElement('p');
            endurance.textContent = data.endurance + " (TB)";
            sectorDiv.appendChild(endurance);

            const encryption = document.createElement('p');
            encryption.textContent = data.encryption;
            sectorDiv.appendChild(encryption);

        } else if (scrollContainerID === "HDD") {
            const capacity = document.createElement('p');
            capacity.textContent = data.capacity + " (TB)";
            sectorDiv.appendChild(capacity);

            const input_interface = document.createElement('p');
            input_interface.textContent = data.input_interface;
            sectorDiv.appendChild(input_interface);

            const form_factor = document.createElement('p');
            form_factor.textContent = data.form_factor;
            sectorDiv.appendChild(form_factor);

            const buffer_size = document.createElement('p');
            buffer_size.textContent = data.buffer_size + " (MB)";
            sectorDiv.appendChild(buffer_size);

            const rotation_speed = document.createElement('p');
            rotation_speed.textContent = data.rotation_speed + " (rpm)";
            sectorDiv.appendChild(rotation_speed);

            const transfer_rate = document.createElement('p');
            transfer_rate.textContent = data.transfer_rate + " (MB/s)";
            sectorDiv.appendChild(transfer_rate);

            const seek_time = document.createElement('p');
            seek_time.textContent = data.seek_time + " (ms)";
            sectorDiv.appendChild(seek_time);

            const power_consumption = document.createElement('p');
            power_consumption.textContent = data.power_consumption + " (W)";
            sectorDiv.appendChild(power_consumption);
        }
        scrollContainer.appendChild(sectorDiv);
    })
}

function generateGPU(datas) {
    generateCode(datas, "GPU", ['Наименование', 'Цена', 'Штатная частота', 'Турбочастота', 'Тип памяти', 'Размер памяти', 'Энергопотребление', 'Интерфейс подключения', 'Система охлаждения', 'Тип и количество видеоразъемов', 'Количество подключаемых одновременно мониторов:'], 'Видеокарты')
}

function generateCPU(datas) {
    generateCode(datas, "CPU", ['Наименование', 'Цена', 'Сокет', 'Количество ядер', 'Количество потоков', 'Штатная частота', 'Турбочастота', 'Размер Кэша', 'Энергопотребление'], 'Процессоры')
}

function generateRAM(datas) {
    generateCode(datas, "RAM", ['Наименование', 'Цена', 'Объём', 'Скорость', 'Тип памяти', 'Задержка памяти', 'Напряжение', 'Теплораспределители'], 'Оперативная память')
}

function generateHDD(datas) {
    generateCode(datas, "HDD", ['Наименование', 'Цена', 'Объём', 'Интерфейс подключения', 'Форм Фактор', 'Размер баффера', 'Скорость вращения шпиндея', 'Максимальная скорость передачи данных', 'Среднее время задержки', 'Энергопотребление'], 'HDD')
}

function generateSSD(datas) {
    generateCode(datas, "SSD", ['Наименование', 'Цена', 'Объём', 'Интерфейс подключения', 'Форм Фактор', 'Скорость чтения', 'Скорость записи', 'Максимальный ресурс записи', 'Аппаратное шифрование данных'], 'SSD')
}


window.onload = function () {
    fetch('/user/comparison/get')
        .then(response => response.json())
        .then(data => {
            // Process the fetched JSON data
            if (data.GPU) {
                generateGPU(data.GPU);
                bestGPU(data.GPU);
            }

            if (data.CPU) {
                generateCPU(data.CPU)
                bestCPU(data.CPU);
            }

            if (data.RAM) {
                generateRAM(data.RAM);
                bestRAM(data.RAM);
            }

            if (data.SSD) {
                generateSSD(data.SSD);
                bestSSD(data.SSD);
            }

            if (data.HDD) {
                generateHDD(data.HDD);
                bestHDD(data.HDD);
            }
        })
        .catch(error => {
            // Handle any errors that occurred during the fetch
            console.error(error);
        });
};

function bestGPU(datas) {
    printInGreen("GPU", findBest(datas, 'core_clock', geq), 0);
    printInGreen("GPU", findBest(datas, 'boost_clock', geq), 1);
    printInGreen("GPU", findBest(datas, 'memory_type', bestGDDR), 2);
    printInGreen("GPU", findBest(datas, 'memory_size', geq), 3);
}

function bestCPU(datas) {
    printInGreen("CPU", findBest(datas, 'core_count', geq), 1);
    printInGreen("CPU", findBest(datas, 'thread_count', geq), 2);
    printInGreen("CPU", findBest(datas, 'base_clock', geq), 3);
    printInGreen("CPU", findBest(datas, 'boost_clock', geq), 4);
    printInGreen("CPU", findBest(datas, 'cache_size', geq), 5);
}

function bestRAM(datas) {
    printInGreen("RAM", findBest(datas, 'capacity', geq), 0);
    printInGreen("RAM", findBest(datas, 'speed', geq), 1);
    printInGreen("RAM", findBest(datas, 'memory_type', bestDDR), 2);
    printInGreen("RAM", findBest(datas, 'cas_latency', leq), 3);
}

function bestSSD(datas) {
    printInGreen("SSD", findBest(datas, 'capacity', geq), 0);
    printInGreen("SSD", findBest(datas, 'read_speed', geq), 3);
    printInGreen("SSD", findBest(datas, 'write_speed', geq), 4);
    printInGreen("SSD", findBest(datas, 'endurance', geq), 5);
}

function bestHDD(datas) {
    printInGreen("HDD", findBest(datas, 'capacity', geq), 0);
    printInGreen("HDD", findBest(datas, 'buffer_size', geq), 3);
    printInGreen("HDD", findBest(datas, 'rotation_speed', geq), 4);
    printInGreen("HDD", findBest(datas, 'transfer_rate', geq), 5);
    printInGreen("HDD", findBest(datas, 'seek_time', leq), 6);
}

function bestDDR(var1, var2) {
    let DDROption = {
        "DDR": 1,
        "DDR2": 2,
        "DDR3": 3,
        "DDR4": 4,
        "DDR5": 5,
    }
    return DDROption[var1] >= DDROption[var2];
}

function bestGDDR(var1, var2) {
    let GDDROption = {
        "GDDR": 1,
        "GDDR2": 2,
        "GDDR3": 3,
        "GDDR4": 4,
        "GDDR5": 5,
        "GDDR6": 6,
        "GDDR6X": 7,
    }
    return GDDROption[var1] >= GDDROption[var2];
}

let leq = (var1, var2) => {
    return var1 <= var2;
}

let geq = (var1, var2) => {
    return var1 >= var2;
}

function findBest(datas, attrib, compareFunction) {
    if (datas === undefined || datas === null) {
        return [];
    }
    
    let bestIndexes = [0];
    let bestValue = datas[0][attrib];

    for (let i = 1; i < datas.length; ++i) {
        let checkingData = datas[i][attrib]
        
        if (compareFunction(checkingData, bestValue)) {
            bestValue = checkingData;

            if (bestValue === datas[bestIndexes[0]][attrib]) {
                bestIndexes.push(i);
            } else {
                bestIndexes = [i];
            }
        }
    }

    return bestIndexes;
}

function printInGreen(scrollContainerID, indexesOfSectors, indexOffset) {
    const scrollDiv = document.getElementById(scrollContainerID);
    if (scrollDiv) {
        for (let i = 0; i < indexesOfSectors.length; ++i) {
            const sectors = scrollDiv.querySelectorAll('.sector')[indexesOfSectors[i] + 1]; // offset the first sector, that contains labels of parameters
            console.log(sectors)
            const p = sectors.querySelector(`p:nth-child(${indexOffset + 5})`); // offset the first 4 (nth-child start with 1 index) labels (image, button, title, price)
            p.style.color = 'green'
        }

    }
}
