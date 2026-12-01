# Concurrency vs Parallelism in JavaScript – Complete Explanation

Concurrency and parallelism are two important concepts in programming, especially when building applications that perform multiple tasks, handle API requests, process large amounts of data, or run background operations.

Although developers often use these terms interchangeably, concurrency and parallelism are not the same thing.

Let's understand both concepts from the basics, using real-world examples, JavaScript code, Node.js examples, and practical use cases.

# 1. What is concurrency?

Concurrency means handling multiple tasks during overlapping periods of time, without necessarily executing them at the exact same moment.

In simple words:

A program starts multiple tasks and makes progress on them by switching between tasks or allowing asynchronous operations to complete independently.

### Real-world example

Imagine a single chef working in a restaurant.

The chef has three tasks:

1. Put a pizza in the oven.
2. Prepare a burger.
3. Make coffee.

The chef doesn't need to stand in front of the oven until the pizza is ready.

Instead:

- Starts baking the pizza.
- While the pizza is baking, prepares the burger.
- While the burger is cooking, prepares coffee.
- Checks the pizza when necessary.

One chef is handling multiple tasks, but isn't doing all three physical activities simultaneously.

This is concurrency.

Over een cor als centrale linking pin

[ornet.nl](https://www.ornet.nl/58986/over-een-cor-als-centrale-linking-pin?utm_source=chatgpt.com)

![Concurrency](image-2.png)

### How concurrency looks in programming

Suppose you have three API requests:

- Fetch user information.
- Fetch product information.
- Fetch order information.

You could execute them one after another:

javascript

```javascript
async function getData() {
  const users = await fetch('/api/users');
  const products = await fetch('/api/products');
  const orders = await fetch('/api/orders');

  console.log('All data fetched');
}

getData();
```

Here, each request waits for the previous request to finish before starting.

This is sequential execution.

Now consider concurrency:

javascript

```javascript
async function getData() {
  const usersPromise = fetch('/api/users');
  const productsPromise = fetch('/api/products');
  const ordersPromise = fetch('/api/orders');

  const users = await usersPromise;
  const products = await productsPromise;
  const orders = await ordersPromise;

  console.log('All data fetched');
}

getData();
```

What's happening?

1. The users request starts.
2. The products request starts.
3. The orders request starts.
4. All three requests can be in progress at the same time.
5. JavaScript waits for their results.

This is concurrent execution.

Important: JavaScript didn't necessarily execute three JavaScript functions simultaneously. The network operations are handled asynchronously by the browser or underlying runtime.

## 2. What is parallelism?

Parallelism means executing multiple tasks at exactly the same time using multiple execution resources, usually multiple CPU cores.

Unlike concurrency, parallelism involves actual simultaneous execution.

### Real-world example

Imagine a restaurant with three chefs.

- Chef 1 prepares pizza.
- Chef 2 prepares a burger.
- Chef 3 makes coffee.

All three chefs work simultaneously.

Montagem de Cozinhas Para Hotéis Angola | Eta Inox: Soluções de Excelê

[etainox.com](https://etainox.com/blogs/news/montagem-de-cozinhas-para-hoteis-angola-eta-inox-solucoes-de-excelencia-para-o-setor-hoteleiro?utm_source=chatgpt.com)

![Parallelism](image-3.png)

This is parallelism.

### How parallelism looks in programming

Suppose you have a large mathematical calculation.

For example:

- Process 1 million numbers.
- Calculate their squares.
- Perform some complex mathematical operations.

If you use only one JavaScript execution thread, the calculations generally execute one at a time.

But if you divide the work among multiple worker threads, different CPU cores can process different portions simultaneously.

JavaScript supports this using Web Workers in browsers and Worker Threads in Node.js.

### Example: Parallel execution using Web Workers

First, create two files.

main.js

javascript

```javascript
const worker = new Worker('worker.js');

worker.postMessage(100000000);

worker.onmessage = function (event) {
  console.log('Result:', event.data);
};

console.log('Main thread is free!');
```

worker.js

javascript

```javascript
self.onmessage = function (event) {
  const number = event.data;

  let sum = 0;

  for (let i = 0; i < number; i++) {
    sum += i;
  }

  self.postMessage(sum);
};
```

What's happening?

1. The main JavaScript thread creates a worker.
2. The main thread sends a message to the worker.
3. The worker performs the calculation independently.
4. The main thread can continue executing other JavaScript code.
5. When the calculation finishes, the worker sends the result back.

How to use client and server-side web workers

[blog.openreplay.com](https://blog.openreplay.com/how-to-use-client-and-server-side-web-workers/?utm_source=chatgpt.com)

![Parallelism](image-4.png)

This is parallelism when the worker and main thread execute simultaneously on separate CPU cores.

Note that creating a worker does not guarantee a separate physical CPU core; the operating system schedules threads onto available cores.

# 3. The biggest difference between concurrency and parallelism

Let's compare them directly.

| Feature                    | Concurrency                                           | Parallelism                           |
| -------------------------- | ----------------------------------------------------- | ------------------------------------- |
| Meaning                    | Multiple tasks make progress over overlapping periods | Multiple tasks execute simultaneously |
| Execution                  | May switch between tasks                              | Executes at the same time             |
| CPU cores                  | Can work with one core                                | Usually uses multiple cores           |
| Main purpose               | Manage multiple tasks efficiently                     | Increase computational throughput     |
| JavaScript example         | `Promise.all()` with API calls                        | Web Workers                           |
| Common use                 | API calls, database queries, I/O                      | Image processing, calculations        |
| Requires multiple threads? | No                                                    | Usually yes                           |

### Visual difference

![alt text](image-5.png)

Remember:

- Concurrency is about dealing with multiple tasks.
- Parallelism is about doing multiple tasks simultaneously.

A program can have concurrency without parallelism. It can also use concurrency and parallelism together.

# 4. How JavaScript actually handles concurrency

This is one of the most important concepts to understand as a JavaScript developer.

JavaScript is traditionally described as a single-threaded language.

What does that mean?

The main JavaScript execution thread has:

- One call stack.
- One task executing at a time.
- An event loop that coordinates asynchronous work.

But JavaScript can still handle many asynchronous operations concurrently.

To understand this, you need to understand four things:

1. Call Stack
2. Web APIs / Runtime APIs
3. Callback Queue
4. Event Loop

## 4.1 Call Stack

The call stack is where JavaScript executes functions.

Example:

javascript

```javascript
function first() {
  console.log('First');

  second();
}

function second() {
  console.log('Second');

  third();
}

function third() {
  console.log('Third');
}

first();
```

Output:

text

```text
First
Second
Third
```

Execution:

text

```text
first()
   |
   v
second()
   |
   v
third()
```

Functions are pushed onto the call stack and removed when execution finishes.

Only one JavaScript function executes on the main thread at a time.

## 4.2 Web APIs / Runtime APIs

JavaScript itself does not directly execute every asynchronous operation.

The runtime provides APIs to handle operations such as:

- `setTimeout()`
- `fetch()`
- DOM events
- Network requests
- File operations in Node.js

For example:

javascript

```javascript
console.log('Start');

setTimeout(() => {
  console.log('Timer finished');
}, 2000);

console.log('End');
```

Output:

text

```text
Start
End
Timer finished
```

Why?

1. `console.log("Start")` executes.
2. `setTimeout()` registers a timer with the runtime.
3. JavaScript continues executing.
4. `console.log("End")` executes.
5. When the timer becomes eligible, its callback is queued.
6. The event loop eventually allows the callback to execute.

The main thread doesn't sit idle for two seconds waiting for the timer.

## 4.3 Callback Queue and Microtask Queue

When asynchronous operations finish, their callbacks need to be scheduled.

There are two important scheduling mechanisms:

Task queue (often called macrotask queue):

- `setTimeout()`
- `setInterval()`
- DOM events
- Other runtime tasks

Microtask queue:

- Promise `.then()`
- Promise `.catch()`
- Promise `.finally()`
- `queueMicrotask()`
- `await` continuation (in normal async function execution)

Microtasks are generally processed before the next task begins.

Example:

javascript

```javascript
console.log('1');

setTimeout(() => {
  console.log('2');
}, 0);

Promise.resolve().then(() => {
  console.log('3');
});

console.log('4');
```

Output:

text

```text
1
4
3
2
```

Why?

1. `1` executes immediately.
2. Timer callback is scheduled as a task.
3. Promise callback is scheduled as a microtask.
4. `4` executes immediately.
5. JavaScript processes pending microtasks: `3`.
6. The timer task executes: `2`.

## 4.4 Event Loop

The event loop coordinates when queued callbacks can execute on the JavaScript thread.

JavaScript Event Loop Explained: Macrotasks, Microtasks, and Async/Await Made Simple - DEV Community

[dev.to](https://dev.to/satishjaiswal/javascript-event-loop-explained-macrotasks-microtasks-and-asyncawait-made-simple-22cd?utm_source=chatgpt.com)

![Event Loop - Node.js](image-6.png)

Simplified execution:

text

```text
          JavaScript Code
                |
                v
            Call Stack
                |
                v
       Async Runtime APIs
                |
                v
       Microtask / Task Queues
                |
                v
             Event Loop
                |
                v
            Call Stack
```

The event loop helps JavaScript remain responsive while asynchronous operations are pending.

Important distinction: The event loop does not itself perform network requests or make CPU-heavy code parallel. It coordinates when JavaScript callbacks execute.

# 5. Concurrency using Promises in JavaScript

Promises are one of the most common ways to implement concurrency.

Let's understand the most important methods.

## A. Sequential execution using await

javascript

```javascript
async function getUsers() {
  const user = await fetch('/api/users');

  const products = await fetch('/api/products');

  const orders = await fetch('/api/orders');

  console.log('Completed');
}
```

Execution:

text

```text
Users request     --------
Products request            --------
Orders request                        --------
```

Each request starts after the previous one completes.

This is sequential asynchronous execution.

## B. Concurrent execution using Promise.all()

javascript

```javascript
async function getUsers() {
  const [users, products, orders] = await Promise.all([
    fetch('/api/users'),
    fetch('/api/products'),
    fetch('/api/orders'),
  ]);

  console.log('Completed');
}
```

Execution:

text

```text
Users request     --------
Products request  --------
Orders request    --------
```

All three requests start without waiting for one another.

`Promise.all()` waits until all promises fulfill.

If any promise rejects, `Promise.all()` rejects immediately, although the other operations are not automatically cancelled.

### When should you use Promise.all()?

Use it when:

- You need multiple API responses.
- Requests are independent.
- You want to reduce total waiting time.
- You need all results before proceeding.

For example, when loading a dashboard:

javascript

```javascript
async function loadDashboard() {
  const [profile, notifications, analytics] = await Promise.all([
    fetch('/api/profile'),
    fetch('/api/notifications'),
    fetch('/api/analytics'),
  ]);

  console.log('Dashboard loaded');
}
```

This is a very common real-world use case.

## C. Promise.allSettled()

What if one API fails but you still want the results of the others?

Use `Promise.allSettled()`.

javascript

```javascript
async function loadData() {
  const results = await Promise.allSettled([
    fetch('/api/users'),
    fetch('/api/products'),
    fetch('/api/orders'),
  ]);

  console.log(results);
}
```

It waits for all promises to settle, whether fulfilled or rejected.

Useful when:

- Loading multiple independent resources.
- Some requests might fail.
- You want to process successful and failed results separately.

## D. Promise.race()

Returns the result of the first promise that settles, whether fulfilled or rejected.

javascript

```javascript
const result = await Promise.race([
  fetch('/api/data'),
  new Promise((_, reject) => setTimeout(() => reject('Timeout'), 5000)),
]);
```

Useful for timeout mechanisms and racing alternative operations.

Note that this example doesn't automatically cancel the losing fetch request.

## E. Promise.any()

Returns the first successfully fulfilled promise.

javascript

```javascript
const result = await Promise.any([
  fetch('https://server1.example.com/data'),
  fetch('https://server2.example.com/data'),
  fetch('https://server3.example.com/data'),
]);
```

Useful when you have multiple alternative servers and need the first successful response.

# 6. Parallelism in JavaScript

Now let's move to actual parallel execution.

JavaScript can achieve parallelism through separate threads or processes.

There are two important environments:

- Browser: Web Workers.
- Node.js: Worker Threads and child processes.

## A. Web Workers

Web Workers allow browser applications to run JavaScript in background threads.

Example:

main.js

javascript

```javascript
const worker = new Worker('worker.js');

worker.postMessage(50000000);

worker.onmessage = (event) => {
  console.log('Calculation result:', event.data);
};

console.log('Main thread continues!');
```

worker.js

javascript

```javascript
self.onmessage = (event) => {
  const limit = event.data;

  let sum = 0;

  for (let i = 0; i < limit; i++) {
    sum += i;
  }

  self.postMessage(sum);
};
```

The worker calculates the sum without blocking the main JavaScript thread.

### Why is this useful?

Imagine you are building an application that processes large images.

Without a worker:

- Image processing blocks the main thread.
- Buttons might stop responding.
- Animations might freeze.
- The user experiences a slow interface.

With a worker:

- Image processing happens in the background.
- The main thread remains responsive.
- The user can continue interacting with the application.

Functional Programming in JavaScript: A Beginner’s Guide | Medium

[medium.com](https://medium.com/%40potatoscript/a-beginners-guide-to-functional-programming-in-javascript-b644bfa02172?utm_source=chatgpt.com)

![Web Workers](image-7.png)

## B. Worker Threads in Node.js

Node.js provides the `worker_threads` module.

Example:

main.js

javascript

```javascript
const { Worker } = require('node:worker_threads');

const worker = new Worker('./worker.js');

worker.on('message', (result) => {
  console.log('Result:', result);
});

worker.on('error', console.error);
```

worker.js

javascript

```javascript
const { parentPort } = require('node:worker_threads');

let sum = 0;

for (let i = 0; i < 100000000; i++) {
  sum += i;
}

parentPort.postMessage(sum);
```

The worker runs JavaScript independently of the main thread.

If the runtime schedules them on different CPU cores, they can execute in parallel.

### When should you use Worker Threads?

- CPU-intensive calculations.
- Large data processing.
- Image or video processing.
- Compression and decompression.
- Cryptographic computations.
- Computationally intensive background tasks.

For many small tasks, creating workers can introduce more overhead than benefit. In production, worker pools are often preferable.

# 7. Concurrency vs Parallelism: Real-world JavaScript examples

Let's understand when each one is appropriate.

Example 1: Fetching multiple APIs

> You need user data, product data, and order data.

> `Concurrency`

> Use `Promise.all()` because these are I/O-bound operations.

![API Dashboard Overview and Request Metrics - Studocu](image-8.png)

Example 2: Image processing

> You need to resize hundreds of large images.

> `Parallelism`

> Use Web Workers or Node.js Worker Threads.

![HP Z6 G5 A Workstation | HP® India](image-9.png)

Example 3: Uploading multiple files

> You need to upload multiple files to a server.

> `Concurrency`

> Use asynchronous requests, possibly with a concurrency limit.

![File Upload Cloud Storage Projects :: Photos, videos, logos, illustrations and branding :: Behance](image-10.png)

Example 4: Scientific calculations

> You need to process millions of mathematical calculations.

> `Parallelism`

> Divide the work among multiple workers.

![GPU-Powered Simulation & Modeling | NVIDIA](image-11.png)

Example 5: E-commerce application

> You need product details, cart information, and recommendations.

> `Concurrency`

> Fetch independent resources concurrently.

![E-commerce Dashboard UI by Md Arafat Rahman on Dribbble](image-12.png)

# 8. Can JavaScript have both concurrency and parallelism?

Absolutely\!

In fact, modern JavaScript applications can use both.

Imagine an application that:

1. Fetches user information from an API.
2. Fetches product information from another API.
3. Processes a large image using a Web Worker.
4. Fetches order history.

Here:

- API requests are concurrent asynchronous operations.
- Image processing is performed in a worker and can execute in parallel.
- The main thread coordinates the application.

Example architecture:

Understanding JavaScript Concurrency: The Big Picture | by Artem Khrienov | Medium

[medium.com](https://medium.com/%40artemkhrenov/understanding-javascript-concurrency-the-big-picture-fd9a62c2a401?utm_source=chatgpt.com)

Simplified code:

javascript

```javascript
async function loadApplication() {
  // Concurrent I/O operations
  const [users, products] = await Promise.all([
    fetch('/api/users'),
    fetch('/api/products'),
  ]);

  // Parallel CPU processing
  const worker = new Worker('worker.js');

  worker.postMessage({
    operation: 'processImage',
    imageData: 'some-data',
  });

  worker.onmessage = (event) => {
    console.log('Image processed:', event.data);
  };

  console.log('Application data loaded');
}

loadApplication();
```

The API calls and worker processing can overlap.

# 9. Important interview question: Is async/await parallel or concurrent?

This is a very common JavaScript interview question.

The answer:

`async/await` is not inherently parallel or concurrent. It is syntax for working with promises. How you structure your asynchronous operations determines whether they run sequentially or concurrently.

Consider these examples.

Example 1: Sequential

javascript

```javascript
async function example() {
  await task1();

  await task2();

  await task3();
}
```

Here, each task starts after the previous task finishes.

Example 2: Concurrent

javascript

```javascript
async function example() {
  const p1 = task1();
  const p2 = task2();
  const p3 = task3();

  await Promise.all([p1, p2, p3]);
}
```

Here, all three tasks are initiated without waiting for one another.

Example 3: Parallel

javascript

```javascript
const worker1 = new Worker('worker1.js');
const worker2 = new Worker('worker2.js');

worker1.postMessage('Task 1');
worker2.postMessage('Task 2');
```

Here, two separate workers can execute JavaScript simultaneously on different CPU cores.

# 10. Another important concept: I/O-bound vs CPU-bound tasks

Understanding this distinction makes it much easier to decide whether to use concurrency or parallelism.

## I/O-bound tasks

I/O-bound means your application spends most of its time waiting for external operations.

Examples:

- API requests.
- Database queries.
- Reading files.
- Uploading files.
- Downloading data.
- Network communication.

For these tasks, concurrency is usually the best choice.

Why?

Because while one operation waits for the network or disk, other operations can make progress.

## CPU-bound tasks

CPU-bound means your application spends most of its time performing calculations.

Examples:

- Sorting extremely large datasets.
- Processing large images.
- Video encoding.
- Complex mathematical calculations.
- Data compression.
- Machine learning computations.

For these tasks, parallelism may improve performance.

Why?

Because multiple workers can divide the computational workload across CPU cores.

How to choose

I/O-boundUse concurrency

`Promise.all()`, `async/await`, asynchronous APIs.

CPU-boundConsider parallelism

Web Workers, Worker Threads, worker pools.

# 11. Common mistakes developers make

These are particularly important to understand.

### Mistake 1: Thinking Promise.all() means parallel execution

javascript

```javascript
await Promise.all([calculateSomething(), calculateSomethingElse()]);
```

If both functions perform heavy synchronous calculations, JavaScript executes those calculations on the same thread, one after another.

`Promise.all()` does not create threads.

### Mistake 2: Thinking setTimeout() creates a new thread

javascript

```javascript
setTimeout(() => {
  for (let i = 0; i < 1000000000; i++) {}
}, 0);
```

This does not create a worker thread.

The callback still executes on the JavaScript thread when scheduled.

### Mistake 3: Thinking async functions automatically run in parallel

javascript

```javascript
async function calculate() {
  let result = 0;

  for (let i = 0; i < 1000000000; i++) {
    result += i;
  }

  return result;
}
```

Calling `calculate()` does not move the loop to another thread.

The synchronous loop still blocks the thread on which it runs.

### Mistake 4: Running unlimited concurrent requests

javascript

```javascript
await Promise.all(files.map((file) => uploadFile(file)));
```

Imagine uploading 10,000 files at once.

This can overload your server, consume too much memory, or trigger rate limits.

A better approach is to limit concurrency using a queue or a fixed number of workers.

# 12. Quick comparison: Which JavaScript feature should you use?

| JavaScript feature     | Main purpose                 | Typical use                     |
| ---------------------- | ---------------------------- | ------------------------------- |
| `async/await`          | Asynchronous control flow    | API calls                       |
| `Promise.all()`        | Concurrent promise execution | Multiple independent APIs       |
| `Promise.allSettled()` | Wait for all outcomes        | Multiple independent operations |
| `Promise.race()`       | First settled promise        | Timeouts                        |
| `Promise.any()`        | First successful promise     | Alternative servers             |
| `setTimeout()`         | Schedule a callback          | Delayed execution               |
| Web Workers            | Background threads           | Browser CPU-intensive tasks     |
| Worker Threads         | Background threads           | Node.js CPU-intensive tasks     |
| Child Processes        | Separate processes           | Running independent programs    |

# 13. Test your understanding

Let's check whether you've understood the difference.

JavaScript concurrency quiz

0/4 answered

1. You need to fetch data from five different APIs at the same time. What should you use?

Web Workers

Promise.all()

setTimeout()

2. You need to process a 500 MB image without freezing the browser UI. What should you use?

Promise.all()

setInterval()

Web Worker

3. Does Promise.all() execute JavaScript functions in parallel?

Yes, always

No, not by itself

Only in Node.js

4. What is concurrency?

Executing everything on multiple CPU cores

Managing multiple tasks with overlapping progress

Executing only one task in the entire application

Check answers

# 14. Final takeaway – Remember this as a JavaScript developer

The easiest way to remember everything:

| Situation                                       | What to use             |
| ----------------------------------------------- | ----------------------- |
| Fetching multiple APIs                          | Concurrency             |
| Multiple database queries                       | Concurrency             |
| Uploading multiple files                        | Concurrency with limits |
| Reading multiple files asynchronously           | Concurrency             |
| Processing large images                         | Parallelism             |
| Video encoding                                  | Parallelism             |
| Heavy mathematical calculations                 | Parallelism             |
| Keeping browser UI responsive during heavy work | Web Workers             |
| CPU-heavy background work in Node.js            | Worker Threads          |

My recommendation: As a JavaScript developer, first become very comfortable with the event loop, promises, `async/await`, and `Promise.all()`. These concepts are fundamental to everyday JavaScript development.

Then learn Web Workers and Node.js Worker Threads to understand how actual parallel execution works.

The most important thing to remember:

- Concurrency = Dealing with multiple tasks at once.
- Parallelism = Doing multiple tasks at the same time.
- JavaScript's event loop enables concurrency.
- Web Workers and Worker Threads enable parallel execution.
