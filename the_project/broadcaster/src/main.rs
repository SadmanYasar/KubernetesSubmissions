use futures::StreamExt;
use serde::{Deserialize, Serialize};
use std::env;

#[derive(Debug, Deserialize)]
struct TodoEvent {
    event: String,
    id: i64,
    text: String,
    #[serde(default)]
    done: bool,
}

#[derive(Serialize)]
struct SlackMessage {
    text: String,
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let nats_url = env::var("NATS_URL").unwrap_or_else(|_| "nats://my-nats.nats.svc.cluster.local:4222".to_string());
    let slack_webhook_url = env::var("SLACK_WEBHOOK_URL").unwrap_or_default();
    let forward_enabled = env::var("FORWARD_ENABLED").unwrap_or_else(|_| "true".to_string()) == "true" && !slack_webhook_url.is_empty();

    println!("Broadcaster service starting...");
    println!("Connecting to NATS at {}...", nats_url);
    if forward_enabled {
        println!("Forwarding enabled to external Slack webhook.");
    } else {
        println!("Forwarding disabled - operating in logging-only mode.");
    }

    let client = async_nats::connect(&nats_url).await?;
    println!("Connected to NATS successfully!");

    let queue_group = "broadcaster-group".to_string();
    let subject = "todos".to_string();

    println!("Subscribing to subject '{}' with queue group '{}'...", subject, queue_group);
    let mut subscriber = client.queue_subscribe(subject, queue_group).await?;
    let http_client = reqwest::Client::new();

    println!("Broadcaster is listening for todo events...");

    while let Some(msg) = subscriber.next().await {
        let payload_str = String::from_utf8_lossy(&msg.payload);
        println!("Received message on subject '{}': {}", msg.subject, payload_str);

        if !forward_enabled {
            println!("Logging only: event not forwarded to external service.");
            continue;
        }

        match serde_json::from_slice::<TodoEvent>(&msg.payload) {
            Ok(event) => {
                let slack_text = match event.event.as_str() {
                    "created" => format!("📝 *New Todo Created:*\n> \"{}\" (ID: {})", event.text, event.id),
                    "updated" => {
                        if event.done {
                            format!("✅ *Todo Completed:*\n> \"{}\" (ID: {})", event.text, event.id)
                        } else {
                            format!("ℹ️ *Todo Updated:*\n> \"{}\" (ID: {})", event.text, event.id)
                        }
                    }
                    _ => format!("📢 *Todo Event ({}):*\n> \"{}\" (ID: {})", event.event, event.text, event.id),
                };

                let slack_payload = SlackMessage { text: slack_text };
                match http_client.post(&slack_webhook_url)
                    .json(&slack_payload)
                    .send()
                    .await {
                        Ok(resp) => {
                            if resp.status().is_success() {
                                println!("Successfully forwarded event to Slack for Todo ID {}", event.id);
                            } else {
                                eprintln!("Failed to forward to Slack: HTTP {}", resp.status());
                            }
                        }
                        Err(e) => eprintln!("Error sending HTTP POST to Slack: {}", e),
                    }
            }
            Err(e) => eprintln!("Error parsing JSON payload: {}", e),
        }
    }

    Ok(())
}
