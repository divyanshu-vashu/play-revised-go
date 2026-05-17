document.addEventListener('DOMContentLoaded', () => {
    // Check if user is logged in
    const userId = localStorage.getItem('user_id');
    if (!userId) {
        window.location.href = '/static/login.html';
        return;
    }

    const todoForm = document.getElementById('todo-form');
    const todoInput = document.getElementById('todo-input');
    const todoItems = document.getElementById('todo-items');
    const userEmailSpan = document.getElementById('user-email');
    const logoutBtn = document.getElementById('logout-btn');
    
    // Display user email
    const userEmail = localStorage.getItem('user_email');
    if (userEmail) {
        userEmailSpan.textContent = userEmail;
    }
    
    // Handle logout
    logoutBtn.addEventListener('click', () => {
        localStorage.removeItem('user_id');
        localStorage.removeItem('user_email');
        localStorage.removeItem('user_name');
        window.location.href = '/static/login.html';
    });
    
    // Handle form submission
    todoForm.addEventListener('submit', function(e) {
        e.preventDefault();
        createtodo();
    });

    function createtodo() {
        const todoText = todoInput.value.trim();
        
        if (!todoText) {
            alert('Please enter a todo item');
            return;
        }

        // Get userid from localStorage or default to "1"
        const user_id = localStorage.getItem('user_id') || "1";

        fetch('/create-todo', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                text: todoText,
                user_id: user_id
            })
        })
        .then(response => response.json())
        .then(data => {
            console.log('Todo created:', data);
            todoInput.value = '';
            fetchTodos();
        })
        .catch(error => {
            console.error('Error creating todo:', error);
            alert('Failed to create todo');
        });
    }

    function fetchTodos() {
        // Get userid from localStorage or default to "1"
        const user_id = localStorage.getItem('user_id') || "1";
        
        fetch('/list-todos', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                user_id: user_id
            })
        })
            .then(response => response.json())
            .then(data => {
                const todos = data.todos;
                todoItems.innerHTML = '';
                
                todos.forEach(todo => {
                    const todoItem = document.createElement('div');
                    todoItem.style.display = 'flex';
                    todoItem.style.alignItems = 'center';
                    todoItem.style.marginBottom = '8px';
                    todoItem.style.backgroundColor = 'white';
                    todoItem.style.padding = '12px';
                    todoItem.style.borderRadius = '8px';
                    todoItem.style.boxShadow = '0 2px 4px rgba(0,0,0,0.1)';
                    todoItem.style.justifyContent = 'space-between';
                    
                    const leftSection = document.createElement('div');
                    leftSection.style.display = 'flex';
                    leftSection.style.alignItems = 'center';
                    leftSection.style.flex = '1';
                    
                    const checkbox = document.createElement('input');
                    checkbox.type = 'checkbox';
                    checkbox.checked = todo.done;
                    checkbox.style.marginRight = '10px';
                    checkbox.addEventListener('change', () => updateTodoStatus(todo.id, checkbox.checked));
                    
                    const textSpan = document.createElement('span');
                    textSpan.textContent = todo.text;
                    textSpan.style.flex = '1';
                    textSpan.style.cursor = 'text';
                    if (todo.done) {
                        textSpan.style.textDecoration = 'line-through';
                        textSpan.style.color = '#888';
                    }
                    
                    // Make text editable on double-click
                    textSpan.addEventListener('dblclick', () => {
                        const input = document.createElement('input');
                        input.type = 'text';
                        input.value = todo.text;
                        input.style.flex = '1';
                        input.style.border = '1px solid #ccc';
                        input.style.padding = '4px';
                        input.style.borderRadius = '4px';
                        
                        input.addEventListener('blur', () => {
                            updateTodoText(todo.id, input.value);
                        });
                        
                        input.addEventListener('keypress', (e) => {
                            if (e.key === 'Enter') {
                                input.blur();
                            }
                        });
                        
                        textSpan.parentNode.replaceChild(input, textSpan);
                        input.focus();
                        input.select();
                    });
                    
                    leftSection.appendChild(checkbox);
                    leftSection.appendChild(textSpan);
                    
                    // Three-dot menu
                    const menuButton = document.createElement('button');
                    menuButton.innerHTML = '⋮';
                    menuButton.style.background = 'none';
                    menuButton.style.border = 'none';
                    menuButton.style.fontSize = '16px';
                    menuButton.style.cursor = 'pointer';
                    menuButton.style.padding = '4px';
                    menuButton.style.borderRadius = '4px';
                    menuButton.title = 'More options';
                    
                    menuButton.addEventListener('click', () => {
                        if (confirm('Delete this todo?')) {
                            deleteTodo(todo.id);
                        }
                    });
                    
                    todoItem.appendChild(leftSection);
                    todoItem.appendChild(menuButton);
                    todoItems.appendChild(todoItem);
                });
            })
            .catch(error => {
                console.error('Error:', error);
                todoItems.innerHTML = '<div>Failed to load todos</div>';
            });
    }

    function updateTodoStatus(todoId, isDone) {
        fetch('/update-todo', {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                todo_id: todoId,
                done: isDone
            })
        })
        .then(response => response.json())
        .then(data => {
            console.log('Todo updated:', data);
            fetchTodos(); // Refresh the list
        })
        .catch(error => {
            console.error('Error updating todo:', error);
            alert('Failed to update todo');
        });
    }

    function updateTodoText(todoId, newText) {
        fetch('/update-todo', {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                todo_id: todoId,
                text: newText
            })
        })
        .then(response => response.json())
        .then(data => {
            console.log('Todo text updated:', data);
            fetchTodos(); // Refresh the list
        })
        .catch(error => {
            console.error('Error updating todo text:', error);
            alert('Failed to update todo text');
        });
    }

    function deleteTodo(todoId) {
        // For now, we'll just refresh since we don't have a delete endpoint yet
        fetchTodos();
    }

    // Initial load
    fetchTodos();
});