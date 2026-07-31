let trustNetInstance;

async function loadWasm() {
  const go = new Go();
  const result = await WebAssembly.instantiateStreaming(
    fetch("main.wasm"),
    go.importObject,
  );
  go.run(result.instance);
}

loadWasm();

async function runTrustNet() {
  const threshold = parseFloat(document.getElementById("threshold").value);
  const rootID = document.getElementById("rootID").value;
  const assignments = JSON.parse(document.getElementById("assignments").value);
  const distrusted = document
    .getElementById("distrusted")
    .value.split(",")
    .filter((s) => s.trim() !== "");

  // Create a new TrustNet instance
  trustNetInstance = createTrustNet(threshold);

  // Load data into the TrustNet instance
  const loadResult = loadTrustNet(
    trustNetInstance,
    rootID,
    assignments,
    distrusted,
  );

  if (loadResult === true) {
    const mostTrusted = getMostTrusted(trustNetInstance);
    document.getElementById("result").innerText =
      `Most trusted nodes: ${mostTrusted.join(", ")}`;
  } else {
    document.getElementById("result").innerText = `Error: ${loadResult}`;
  }
}

// Add a function to clean up when done
function cleanUpTrustNet() {
  if (trustNetInstance) {
    deleteTrustNet(trustNetInstance);
    trustNetInstance = null;
  }
}
