# 🛠️ SDK Examples

Contoh integrasi ZendGo dengan berbagai programming language dan framework.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Node.js](#nodejs)
2. [Python](#python)
3. [PHP](#php)
4. [Go](#go)
5. [Java](#java)
6. [C#](#c)

---

## Node.js

### Installation

```bash
npm install axios
```

### Basic Setup

```javascript
const axios = require('axios');

const zendgo = axios.create({
  baseURL: 'http://localhost:3000/api',
  headers: {
    'X-API-Key': 'zendgo_xxxxx...',
    'Content-Type': 'application/json'
  }
});

module.exports = zendgo;
```

### Send Text Message

```javascript
const zendgo = require('./zendgo');

async function sendTextMessage(sessionId, recipient, message) {
  try {
    const response = await zendgo.post('/messages/text', {
      session_id: sessionId,
      recipient: recipient,
      message: message
    });
    
    console.log('Message sent:', response.data);
    return response.data;
  } catch (error) {
    console.error('Error sending message:', error.response?.data || error.message);
    throw error;
  }
}

// Usage
sendTextMessage(
  '6281234567890_1773456789',
  '6289876543210',
  'Hello from Node.js!'
);
```

### Send Image Message

```javascript
async function sendImageMessage(sessionId, recipient, imageUrl, caption) {
  const response = await zendgo.post('/messages/image', {
    session_id: sessionId,
    recipient: recipient,
    image_url: imageUrl,
    caption: caption
  });
  
  return response.data;
}

// Usage
sendImageMessage(
  'session_id',
  '6289876543210',
  'https://example.com/image.jpg',
  'Check this out!'
);
```

### Create Session

```javascript
async function createSession(phoneNumber) {
  const response = await zendgo.post('/sessions', {
    phone_number: phoneNumber
  });
  
  return response.data;
}

// Usage
createSession('6281234567890');
```

### Generate Pairing Code

```javascript
async function generatePairingCode(sessionId) {
  const response = await zendgo.post(`/sessions/${sessionId}/pair`);
  
  return response.data;
}

// Usage
generatePairingCode('6281234567890_1773456789');
```

### Get Message History

```javascript
async function getMessageHistory(filters = {}) {
  const response = await zendgo.get('/messages/history', { params: filters });
  
  return response.data;
}

// Usage
getMessageHistory({
  session_id: 'session_id',
  limit: 50,
  offset: 0
});
```

### Complete Class Example

```javascript
class ZendGoClient {
  constructor(apiKey, baseUrl = 'http://localhost:3000/api') {
    this.apiKey = apiKey;
    this.baseUrl = baseUrl;
    
    this.client = axios.create({
      baseURL: baseUrl,
      headers: {
        'X-API-Key': apiKey,
        'Content-Type': 'application/json'
      }
    });
  }

  async sendText(sessionId, recipient, message) {
    const response = await this.client.post('/messages/text', {
      session_id: sessionId,
      recipient: recipient,
      message: message
    });
    return response.data;
  }

  async sendImage(sessionId, recipient, imageUrl, caption) {
    const response = await this.client.post('/messages/image', {
      session_id: sessionId,
      recipient: recipient,
      image_url: imageUrl,
      caption: caption
    });
    return response.data;
  }

  async createSession(phoneNumber) {
    const response = await this.client.post('/sessions', {
      phone_number: phoneNumber
    });
    return response.data;
  }

  async generatePairingCode(sessionId) {
    const response = await this.client.post(`/sessions/${sessionId}/pair`);
    return response.data;
  }

  async getSessionStatus(sessionId) {
    const response = await this.client.get(`/sessions/${sessionId}/status`);
    return response.data;
  }

  async getMessageHistory(filters = {}) {
    const response = await this.client.get('/messages/history', { params: filters });
    return response.data;
  }

  async createApiKey(name, options = {}) {
    const response = await this.client.post('/keys', {
      name: name,
      user_id: options.userId,
      rate_limit: options.rateLimit,
      rate_window: options.rateWindow
    });
    return response.data;
  }
}

// Usage
const client = new ZendGoClient('zendgo_xxxxx...');

async function main() {
  // Send message
  const result = await client.sendText(
    'session_id',
    '6289876543210',
    'Hello from Node.js!'
  );
  console.log(result);
}

main();
```

---

## Python

### Installation

```bash
pip install requests
```

### Basic Setup

```python
import requests

class ZendGoClient:
    def __init__(self, api_key, base_url='http://localhost:3000/api'):
        self.api_key = api_key
        self.base_url = base_url
        self.session = requests.Session()
        self.session.headers.update({
            'X-API-Key': api_key,
            'Content-Type': 'application/json'
        })
    
    def _request(self, method, endpoint, **kwargs):
        url = f"{self.base_url}{endpoint}"
        response = self.session.request(method, url, **kwargs)
        response.raise_for_status()
        return response.json()
```

### Send Text Message

```python
def send_text_message(self, session_id, recipient, message):
    """Send text message"""
    data = {
        'session_id': session_id,
        'recipient': recipient,
        'message': message
    }
    return self._request('POST', '/messages/text', json=data)

# Usage
client = ZendGoClient('zendgo_xxxxx...')
result = client.send_text_message(
    '6281234567890_1773456789',
    '6289876543210',
    'Hello from Python!'
)
print(result)
```

### Send Image Message

```python
def send_image_message(self, session_id, recipient, image_url, caption=''):
    """Send image message"""
    data = {
        'session_id': session_id,
        'recipient': recipient,
        'image_url': image_url,
        'caption': caption
    }
    return self._request('POST', '/messages/image', json=data)
```

### Create Session

```python
def create_session(self, phone_number):
    """Create new session"""
    data = {'phone_number': phone_number}
    return self._request('POST', '/sessions', json=data)
```

### Generate Pairing Code

```python
def generate_pairing_code(self, session_id):
    """Generate pairing code for session"""
    return self._request('POST', f'/sessions/{session_id}/pair')
```

### Get Message History

```python
def get_message_history(self, **filters):
    """Get message history with filters"""
    return self._request('GET', '/messages/history', params=filters)
```

### Complete Example

```python
import requests
from typing import Optional, Dict, List

class ZendGoClient:
    """ZendGo WhatsApp Gateway Client"""
    
    def __init__(self, api_key: str, base_url: str = 'http://localhost:3000/api'):
        self.api_key = api_key
        self.base_url = base_url
        self.session = requests.Session()
        self.session.headers.update({
            'X-API-Key': api_key,
            'Content-Type': 'application/json'
        })
    
    def _request(self, method: str, endpoint: str, **kwargs) -> Dict:
        url = f"{self.base_url}{endpoint}"
        try:
            response = self.session.request(method, url, **kwargs)
            response.raise_for_status()
            return response.json()
        except requests.exceptions.HTTPError as e:
            error_data = e.response.json() if e.response else {}
            raise Exception(f"API Error: {error_data.get('message', str(e))}")
    
    # Session Management
    def create_session(self, phone_number: str) -> Dict:
        """Create new WhatsApp session"""
        return self._request('POST', '/sessions', json={'phone_number': phone_number})
    
    def list_sessions(self) -> List[Dict]:
        """List all sessions"""
        response = self._request('GET', '/sessions')
        return response.get('data', [])
    
    def get_session_status(self, session_id: str) -> Dict:
        """Get session connection status"""
        return self._request('GET', f'/sessions/{session_id}/status')
    
    def generate_pairing_code(self, session_id: str) -> Dict:
        """Generate pairing code for session"""
        return self._request('POST', f'/sessions/{session_id}/pair')
    
    def disconnect_session(self, session_id: str) -> Dict:
        """Disconnect session"""
        return self._request('POST', f'/sessions/{session_id}/disconnect')
    
    def delete_session(self, session_id: str) -> Dict:
        """Delete session permanently"""
        return self._request('DELETE', f'/sessions/{session_id}')
    
    # Messages
    def send_text(self, session_id: str, recipient: str, message: str) -> Dict:
        """Send text message"""
        data = {
            'session_id': session_id,
            'recipient': recipient,
            'message': message
        }
        return self._request('POST', '/messages/text', json=data)
    
    def send_image(self, session_id: str, recipient: str, 
                   image_url: str, caption: str = '') -> Dict:
        """Send image message"""
        data = {
            'session_id': session_id,
            'recipient': recipient,
            'image_url': image_url,
            'caption': caption
        }
        return self._request('POST', '/messages/image', json=data)
    
    def send_video(self, session_id: str, recipient: str,
                   video_url: str, caption: str = '') -> Dict:
        """Send video message"""
        data = {
            'session_id': session_id,
            'recipient': recipient,
            'video_url': video_url,
            'caption': caption
        }
        return self._request('POST', '/messages/video', json=data)
    
    def send_document(self, session_id: str, recipient: str,
                      document_url: str, caption: str, file_name: str) -> Dict:
        """Send document message"""
        data = {
            'session_id': session_id,
            'recipient': recipient,
            'document_url': document_url,
            'caption': caption,
            'file_name': file_name
        }
        return self._request('POST', '/messages/document', json=data)
    
    def send_location(self, session_id: str, recipient: str,
                      latitude: float, longitude: float,
                      name: str = '', address: str = '') -> Dict:
        """Send location message"""
        data = {
            'session_id': session_id,
            'recipient': recipient,
            'latitude': latitude,
            'longitude': longitude,
            'name': name,
            'address': address
        }
        return self._request('POST', '/messages/location', json=data)
    
    def send_contact(self, session_id: str, recipient: str,
                     display_name: str, vcard: str) -> Dict:
        """Send contact message"""
        data = {
            'session_id': session_id,
            'recipient': recipient,
            'display_name': display_name,
            'vcard': vcard
        }
        return self._request('POST', '/messages/contact', json=data)
    
    # Message History
    def get_message_history(self, **filters) -> Dict:
        """Get message history with filters"""
        return self._request('GET', '/messages/history', params=filters)
    
    def get_message_detail(self, message_id: int) -> Dict:
        """Get detailed message log"""
        return self._request('GET', f'/messages/history/{message_id}')
    
    # API Key Management
    def create_api_key(self, name: str, user_id: str = '',
                       rate_limit: int = 100, rate_window: int = 3600) -> Dict:
        """Create new API key"""
        data = {
            'name': name,
            'user_id': user_id,
            'rate_limit': rate_limit,
            'rate_window': rate_window
        }
        return self._request('POST', '/keys', json=data)
    
    def list_api_keys(self, user_id: Optional[str] = None) -> List[Dict]:
        """List API keys"""
        params = {'user_id': user_id} if user_id else {}
        response = self._request('GET', '/keys', params=params)
        return response.get('data', [])
    
    def revoke_api_key(self, key: str) -> Dict:
        """Revoke API key"""
        return self._request('DELETE', f'/keys/{key}')
    
    def delete_api_key(self, key: str) -> Dict:
        """Delete API key permanently"""
        return self._request('DELETE', f'/keys/{key}/permanent')


# Example Usage
if __name__ == '__main__':
    # Initialize client
    client = ZendGoClient('zendgo_xxxxx...')
    
    # Create session
    session = client.create_session('6281234567890')
    print(f"Session created: {session['data']['session_id']}")
    
    # Generate pairing code
    pairing = client.generate_pairing_code(session['data']['session_id'])
    print(f"Pairing code: {pairing['data']['pairing_code']}")
    
    # Send message
    result = client.send_text(
        session['data']['session_id'],
        '6289876543210',
        'Hello from Python!'
    )
    print(f"Message sent: {result['data']['message_id']}")
```

---

## PHP

### Installation

```bash
composer require guzzlehttp/guzzle
```

### Basic Setup

```php
<?php

require 'vendor/autoload.php';

use GuzzleHttp\Client;

class ZendGoClient {
    private $client;
    private $apiKey;
    
    public function __construct($apiKey, $baseUrl = 'http://localhost:3000/api') {
        $this->apiKey = $apiKey;
        $this->client = new Client([
            'base_uri' => $baseUrl,
            'headers' => [
                'X-API-Key' => $apiKey,
                'Content-Type' => 'application/json'
            ]
        ]);
    }
    
    private function request($method, $endpoint, $data = []) {
        try {
            $options = [];
            if (!empty($data)) {
                $options['json'] = $data;
            }
            
            $response = $this->client->request($method, $endpoint, $options);
            return json_decode($response->getBody(), true);
        } catch (\Exception $e) {
            throw new Exception('API Error: ' . $e->getMessage());
        }
    }
    
    public function sendTextMessage($sessionId, $recipient, $message) {
        return $this->request('POST', '/messages/text', [
            'session_id' => $sessionId,
            'recipient' => $recipient,
            'message' => $message
        ]);
    }
    
    public function sendImageMessage($sessionId, $recipient, $imageUrl, $caption = '') {
        return $this->request('POST', '/messages/image', [
            'session_id' => $sessionId,
            'recipient' => $recipient,
            'image_url' => $imageUrl,
            'caption' => $caption
        ]);
    }
    
    public function createSession($phoneNumber) {
        return $this->request('POST', '/sessions', [
            'phone_number' => $phoneNumber
        ]);
    }
    
    public function generatePairingCode($sessionId) {
        return $this->request('POST', "/sessions/{$sessionId}/pair");
    }
    
    public function getSessionStatus($sessionId) {
        return $this->request('GET', "/sessions/{$sessionId}/status");
    }
    
    public function getMessageHistory($filters = []) {
        return $this->request('GET', '/messages/history', $filters);
    }
}

// Usage
$client = new ZendGoClient('zendgo_xxxxx...');

$result = $client->sendTextMessage(
    '6281234567890_1773456789',
    '6289876543210',
    'Hello from PHP!'
);

echo "Message sent: " . $result['data']['message_id'];
```

---

## Go

### Installation

```bash
go get github.com/go-resty/resty/v2
```

### Basic Setup

```go
package main

import (
    "fmt"
    "github.com/go-resty/resty/v2"
)

type ZendGoClient struct {
    client *resty.Client
    APIKey string
}

func NewZendGoClient(apiKey, baseURL string) *ZendGoClient {
    client := resty.New()
    client.SetBaseURL(baseURL)
    client.SetHeader("X-API-Key", apiKey)
    client.SetHeader("Content-Type", "application/json")
    
    return &ZendGoClient{
        client: client,
        APIKey: apiKey,
    }
}

type TextMessageRequest struct {
    SessionID string `json:"session_id"`
    Recipient string `json:"recipient"`
    Message   string `json:"message"`
}

type Response struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data"`
    Message string      `json:"message"`
}

func (c *ZendGoClient) SendTextMessage(sessionID, recipient, message string) (*Response, error) {
    req := TextMessageRequest{
        SessionID: sessionID,
        Recipient: recipient,
        Message:   message,
    }
    
    var resp Response
    _, err := c.client.R().
        SetBody(req).
        SetResult(&resp).
        Post("/messages/text")
    
    if err != nil {
        return nil, err
    }
    
    return &resp, nil
}

func (c *ZendGoClient) CreateSession(phoneNumber string) (*Response, error) {
    var resp Response
    _, err := c.client.R().
        SetBody(map[string]string{"phone_number": phoneNumber}).
        SetResult(&resp).
        Post("/sessions")
    
    return &resp, err
}

func (c *ZendGoClient) GeneratePairingCode(sessionID string) (*Response, error) {
    var resp Response
    _, err := c.client.R().
        SetResult(&resp).
        Post(fmt.Sprintf("/sessions/%s/pair", sessionID))
    
    return &resp, err
}

// Usage
func main() {
    client := NewZendGoClient("zendgo_xxxxx...", "http://localhost:3000/api")
    
    resp, err := client.SendTextMessage(
        "6281234567890_1773456789",
        "6289876543210",
        "Hello from Go!",
    )
    
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    fmt.Println("Message sent:", resp.Data)
}
```

---

## Java

### Maven Dependency

```xml
<dependency>
    <groupId>com.squareup.retrofit2</groupId>
    <artifactId>retrofit</artifactId>
    <version>2.9.0</version>
</dependency>
<dependency>
    <groupId>com.squareup.retrofit2</groupId>
    <artifactId>converter-gson</artifactId>
    <version>2.9.0</version>
</dependency>
```

### Basic Setup

```java
import retrofit2.*;
import retrofit2.converter.gson.GsonConverterFactory;
import java.io.IOException;

public class ZendGoClient {
    private final ZendGoApi api;
    
    public interface ZendGoApi {
        @Headers("X-API-Key: {apiKey}")
        @POST("messages/text")
        Call<Response> sendTextMessage(@Header("X-API-Key") String apiKey,
                                       @Body TextMessageRequest request);
        
        @POST("sessions")
        Call<Response> createSession(@Header("X-API-Key") String apiKey,
                                     @Body SessionRequest request);
    }
    
    public ZendGoClient(String apiKey, String baseUrl) {
        Retrofit retrofit = new Retrofit.Builder()
            .baseUrl(baseUrl)
            .addConverterFactory(GsonConverterFactory.create())
            .build();
        
        api = retrofit.create(ZendGoApi.class);
    }
    
    public Response sendTextMessage(String apiKey, String sessionId, 
                                    String recipient, String message) throws IOException {
        TextMessageRequest request = new TextMessageRequest(sessionId, recipient, message);
        return api.sendTextMessage(apiKey, request).execute().body();
    }
}

// Usage
ZendGoClient client = new ZendGoClient("zendgo_xxxxx...", "http://localhost:3000/api/");
Response response = client.sendTextMessage(
    "zendgo_xxxxx...",
    "session_id",
    "6289876543210",
    "Hello from Java!"
);
```

---

## C#

### NuGet Package

```bash
dotnet add package Newtonsoft.Json
dotnet add package System.Net.Http
```

### Basic Setup

```csharp
using System;
using System.Net.Http;
using System.Text;
using System.Threading.Tasks;
using Newtonsoft.Json;

public class ZendGoClient
{
    private readonly HttpClient _httpClient;
    private readonly string _apiKey;
    
    public ZendGoClient(string apiKey, string baseUrl = "http://localhost:3000/api")
    {
        _apiKey = apiKey;
        _httpClient = new HttpClient
        {
            BaseAddress = new Uri(baseUrl)
        };
        _httpClient.DefaultRequestHeaders.Add("X-API-Key", apiKey);
        _httpClient.DefaultRequestHeaders.Add("Content-Type", "application/json");
    }
    
    public async Task<Response> SendTextMessage(string sessionId, string recipient, string message)
    {
        var requestBody = new
        {
            session_id = sessionId,
            recipient = recipient,
            message = message
        };
        
        var content = new StringContent(
            JsonConvert.SerializeObject(requestBody),
            Encoding.UTF8,
            "application/json"
        );
        
        var response = await _httpClient.PostAsync("/messages/text", content);
        var responseString = await response.Content.ReadAsStringAsync();
        
        return JsonConvert.DeserializeObject<Response>(responseString);
    }
    
    public async Task<Response> CreateSession(string phoneNumber)
    {
        var requestBody = new { phone_number = phoneNumber };
        var content = new StringContent(
            JsonConvert.SerializeObject(requestBody),
            Encoding.UTF8,
            "application/json"
        );
        
        var response = await _httpClient.PostAsync("/sessions", content);
        var responseString = await response.Content.ReadAsStringAsync();
        
        return JsonConvert.DeserializeObject<Response>(responseString);
    }
}

public class Response
{
    public bool Success { get; set; }
    public object Data { get; set; }
    public string Message { get; set; }
}

// Usage
var client = new ZendGoClient("zendgo_xxxxx...");
var response = await client.SendTextMessage(
    "session_id",
    "6289876543210",
    "Hello from C#!"
);
```

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
