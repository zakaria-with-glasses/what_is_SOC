function one_request(url) {
  let slot = document.getElementById("slot");
  if (!slot) {
    console.error("NO SLOT SELECTOR");
  } else {
    fetch(url, {
      method: "GET",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ msg: "hello there!" }),
    })
      .then((res) => res.json())
      .then((data) => {
        slot.textContent = JSON.stringify(data);
      })
      .catch((e) => console.error(e));
  }
}

function flood_target(num_req, url) {
  // num_req: the number of consecutive requests to be sent to the server.
  let slot = document.getElementById("slot");

  for (let i = 0; i < num_req; i++) {
    fetch(url, {
      method: "GET",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ msg: "hello there!" }),
    })
      .then((res) => res.json())
      .then((data) => {
        if (i == num_req - 1) {
          slot.textContent = JSON.stringify(data);
        }
      })
      .catch((e) => (dat = e));
  }
}
