import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './RulesManagement.css';

const RulesManagement = () => {
  const [rules, setRules] = useState([]);
  const [newRule, setNewRule] = useState({
    url_pattern: '',
    ttl: 300,
    method: 'GET'
  });
  const [editingRule, setEditingRule] = useState(null);
  const [loading, setLoading] = useState(false);

  const apiUrl = process.env.REACT_APP_API_URL || `${window.location.origin}/api`;

  useEffect(() => {
    fetchRules();
  }, []);

  const fetchRules = async () => {
    try {
      setLoading(true);
      const response = await axios.get(`${apiUrl}/rules`);
      setRules(response.data);
    } catch (error) {
      console.error('Error fetching rules:', error);
    } finally {
      setLoading(false);
    }
  };

  const createRule = async (e) => {
    e.preventDefault();
    try {
      setLoading(true);
      await axios.post(`${apiUrl}/rules`, newRule);
      setNewRule({ url_pattern: '', ttl: 300, method: 'GET' });
      fetchRules();
    } catch (error) {
      console.error('Error creating rule:', error);
    } finally {
      setLoading(false);
    }
  };

  const updateRule = async (e) => {
    e.preventDefault();
    try {
      setLoading(true);
      await axios.put(`${apiUrl}/rules/${editingRule.id}`, editingRule);
      setEditingRule(null);
      fetchRules();
    } catch (error) {
      console.error('Error updating rule:', error);
    } finally {
      setLoading(false);
    }
  };

  const deleteRule = async (id) => {
    if (window.confirm('Are you sure you want to delete this rule?')) {
      try {
        setLoading(true);
        await axios.delete(`${apiUrl}/rules/${id}`);
        fetchRules();
      } catch (error) {
        console.error('Error deleting rule:', error);
      } finally {
        setLoading(false);
      }
    }
  };

  const startEdit = (rule) => {
    setEditingRule({ ...rule });
  };

  const cancelEdit = () => {
    setEditingRule(null);
  };

  const handleInputChange = (e, field) => {
    if (editingRule) {
      setEditingRule({ ...editingRule, [field]: e.target.value });
    } else {
      setNewRule({ ...newRule, [field]: e.target.value });
    }
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleString();
  };

  return (
    <div className="rules-management">
      <h1>Cache Rules Management</h1>

      {/* Create New Rule Form */}
      <div className="create-rule-section">
        <h2>Create New Rule</h2>
        <form onSubmit={createRule} className="rule-form">
          <div className="form-group">
            <label>URL Pattern:</label>
            <input
              type="text"
              value={newRule.url_pattern}
              onChange={(e) => handleInputChange(e, 'url_pattern')}
              placeholder="e.g., /api/users.*"
              required
            />
          </div>
          <div className="form-group">
            <label>TTL (seconds):</label>
            <input
              type="number"
              value={newRule.ttl}
              onChange={(e) => handleInputChange(e, 'ttl')}
              min="1"
              required
            />
          </div>
          <div className="form-group">
            <label>HTTP Method:</label>
            <select
              value={newRule.method}
              onChange={(e) => handleInputChange(e, 'method')}
            >
              <option value="GET">GET</option>
              <option value="POST">POST</option>
              <option value="PUT">PUT</option>
              <option value="DELETE">DELETE</option>
              <option value="*">All Methods</option>
            </select>
          </div>
          <button type="submit" disabled={loading}>
            {loading ? 'Creating...' : 'Create Rule'}
          </button>
        </form>
      </div>

      {/* Rules List */}
      <div className="rules-list-section">
        <h2>Current Rules</h2>
        {loading ? (
          <div className="loading">Loading rules...</div>
        ) : (
          <div className="rules-table">
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>URL Pattern</th>
                  <th>TTL</th>
                  <th>Method</th>
                  <th>Created</th>
                  <th>Updated</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {rules.map((rule) => (
                  <tr key={rule.id}>
                    <td>{rule.id}</td>
                    <td>{rule.url_pattern}</td>
                    <td>{rule.ttl}s</td>
                    <td>{rule.method}</td>
                    <td>{formatDate(rule.created_at)}</td>
                    <td>{rule.updated_at ? formatDate(rule.updated_at) : 'Never'}</td>
                    <td>
                      <button
                        onClick={() => startEdit(rule)}
                        className="edit-btn"
                      >
                        Edit
                      </button>
                      <button
                        onClick={() => deleteRule(rule.id)}
                        className="delete-btn"
                      >
                        Delete
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Edit Rule Modal */}
      {editingRule && (
        <div className="modal-overlay">
          <div className="modal">
            <h2>Edit Rule</h2>
            <form onSubmit={updateRule} className="rule-form">
              <div className="form-group">
                <label>URL Pattern:</label>
                <input
                  type="text"
                  value={editingRule.url_pattern}
                  onChange={(e) => handleInputChange(e, 'url_pattern')}
                  required
                />
              </div>
              <div className="form-group">
                <label>TTL (seconds):</label>
                <input
                  type="number"
                  value={editingRule.ttl}
                  onChange={(e) => handleInputChange(e, 'ttl')}
                  min="1"
                  required
                />
              </div>
              <div className="form-group">
                <label>HTTP Method:</label>
                <select
                  value={editingRule.method}
                  onChange={(e) => handleInputChange(e, 'method')}
                >
                  <option value="GET">GET</option>
                  <option value="POST">POST</option>
                  <option value="PUT">PUT</option>
                  <option value="DELETE">DELETE</option>
                  <option value="*">All Methods</option>
                </select>
              </div>
              <div className="modal-actions">
                <button type="submit" disabled={loading}>
                  {loading ? 'Updating...' : 'Update Rule'}
                </button>
                <button type="button" onClick={cancelEdit}>
                  Cancel
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default RulesManagement;
