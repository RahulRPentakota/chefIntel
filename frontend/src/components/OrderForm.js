import React, { useState } from 'react';
import './OrderForm.css';

const OrderForm = ({ onSubmit, onCancel }) => {
  const [tableNumber, setTableNumber] = useState('');
  const [items, setItems] = useState([
    { name: '', quantity: 1, price: 0, notes: '' },
  ]);

  const handleItemChange = (index, field, value) => {
    const newItems = [...items];
    if (field === 'quantity' || field === 'price') {
      newItems[index][field] = parseFloat(value) || 0;
    } else {
      newItems[index][field] = value;
    }
    setItems(newItems);
  };

  const addItem = () => {
    setItems([...items, { name: '', quantity: 1, price: 0, notes: '' }]);
  };

  const removeItem = (index) => {
    if (items.length > 1) {
      setItems(items.filter((_, i) => i !== index));
    }
  };

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!tableNumber || items.some(item => !item.name || item.price <= 0)) {
      return;
    }
    onSubmit({ table_number: tableNumber, items });
  };

  return (
    <div className="order-form-card">
      <h2>Create New Order</h2>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label>Table Number</label>
          <input
            type="text"
            value={tableNumber}
            onChange={(e) => setTableNumber(e.target.value)}
            required
            placeholder="e.g., T-01"
          />
        </div>

        <div className="form-group">
          <label>Order Items</label>
          {items.map((item, index) => (
            <div key={index} className="order-item-form">
              <input
                type="text"
                placeholder="Item name"
                value={item.name}
                onChange={(e) => handleItemChange(index, 'name', e.target.value)}
                required
              />
              <input
                type="number"
                placeholder="Qty"
                value={item.quantity}
                onChange={(e) => handleItemChange(index, 'quantity', e.target.value)}
                min="1"
                required
              />
              <input
                type="number"
                placeholder="Price"
                step="0.01"
                value={item.price}
                onChange={(e) => handleItemChange(index, 'price', e.target.value)}
                min="0"
                required
              />
              <input
                type="text"
                placeholder="Notes (optional)"
                value={item.notes}
                onChange={(e) => handleItemChange(index, 'notes', e.target.value)}
              />
              {items.length > 1 && (
                <button
                  type="button"
                  className="btn btn-danger"
                  onClick={() => removeItem(index)}
                >
                  Remove
                </button>
              )}
            </div>
          ))}
          <button
            type="button"
            className="btn btn-secondary"
            onClick={addItem}
          >
            Add Item
          </button>
        </div>

        <div className="form-actions">
          <button type="submit" className="btn btn-primary">
            Create Order
          </button>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={onCancel}
          >
            Cancel
          </button>
        </div>
      </form>
    </div>
  );
};

export default OrderForm;
