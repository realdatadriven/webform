import "./style.css";

const app = document.querySelector("#app");
let entities = [];
let selectedEntity = null;

app.innerHTML = `
  <div class="min-h-screen bg-base-200">
    <div class="navbar bg-base-100 border-b">
      <div class="flex-1 px-4"><span class="text-xl font-bold">WebForm</span></div>
      <div class="badge badge-primary badge-outline mr-4">Local database</div>
    </div>
    <main class="container mx-auto p-6">
      <div class="grid gap-6 lg:grid-cols-[320px_minmax(0,1fr)]">
        <aside>
          <div class="card bg-base-100 shadow">
            <div class="card-body">
              <h2 class="card-title">Data structures</h2>
              <div id="entity-list" class="space-y-2"></div>
              <button id="new-entity" class="btn btn-primary btn-sm">New entity</button>
            </div>
          </div>
        </aside>
        <section id="workspace"></section>
      </div>
    </main>
  </div>
`;

document.querySelector("#new-entity").addEventListener("click", showEntityForm);

async function listEntities() {
  try {
    entities = await window.go.main.App.ListEntities();
  } catch (error) {
    entities = [];
    console.error(error);
  }
  renderEntityList();
}

function renderEntityList() {
  const container = document.querySelector("#entity-list");
  if (!entities.length) {
    container.innerHTML = `<p class="text-sm opacity-70">No entities yet.</p>`;
    return;
  }
  container.innerHTML = entities.map((entity) => `
    <button class="btn btn-block justify-start ${selectedEntity?.id === entity.id ? "btn-active" : "btn-ghost"}"
      data-entity-id="${entity.id}">
      <span>${escapeHtml(entity.name)}</span>
      <span class="badge badge-sm ml-auto">${entity.fields?.length || 0}</span>
    </button>
  `).join("");
  container.querySelectorAll("[data-entity-id]").forEach((button) => {
    button.addEventListener("click", () => openEntity(Number(button.dataset.entityId)));
  });
}

function showEntityForm() {
  selectedEntity = null;
  renderEntityList();
  document.querySelector("#workspace").innerHTML = `
    <div class="card bg-base-100 shadow">
      <div class="card-body">
        <h2 class="card-title">Create data structure</h2>
        <div class="grid gap-4 md:grid-cols-2">
          <label class="form-control">
            <span class="label-text mb-1">Name</span>
            <input id="entity-name" class="input input-bordered" placeholder="Customer" />
          </label>
          <label class="form-control">
            <span class="label-text mb-1">Description</span>
            <input id="entity-description" class="input input-bordered" />
          </label>
        </div>
        <div id="field-builder" class="space-y-2 mt-2"></div>
        <button id="add-field" class="btn btn-outline btn-sm w-fit">Add field</button>
        <div class="card-actions justify-end">
          <button id="save-entity" class="btn btn-primary">Create entity</button>
        </div>
        <div id="entity-error" class="alert alert-error hidden"></div>
      </div>
    </div>
  `;
  addFieldRow();
  document.querySelector("#add-field").addEventListener("click", addFieldRow);
  document.querySelector("#save-entity").addEventListener("click", saveEntity);
}

function addFieldRow() {
  const row = document.createElement("div");
  row.className = "grid gap-2 md:grid-cols-[1fr_1fr_160px_80px_80px]";
  row.innerHTML = `
    <input class="field-name input input-bordered input-sm" placeholder="Field name" />
    <input class="field-label input input-bordered input-sm" placeholder="Display label" />
    <select class="field-type select select-bordered select-sm">
      <option value="text">Text</option>
      <option value="email">Email</option>
      <option value="phone">Phone</option>
      <option value="date">Date</option>
      <option value="datetime">Date & time</option>
      <option value="boolean">Boolean</option>
      <option value="integer">Integer</option>
      <option value="decimal">Decimal</option>
      <option value="lookup">Lookup</option>
    </select>
    <label class="label cursor-pointer"><span class="label-text">Required</span>
      <input type="checkbox" class="field-required checkbox checkbox-sm" />
    </label>
    <label class="label cursor-pointer"><span class="label-text">Unique</span>
      <input type="checkbox" class="field-unique checkbox checkbox-sm" />
    </label>
  `;
  document.querySelector("#field-builder").append(row);
}

async function saveEntity() {
  const fields = [...document.querySelectorAll("#field-builder > div")].map((row, position) => ({
    name: row.querySelector(".field-name").value,
    label: row.querySelector(".field-label").value,
    fieldType: row.querySelector(".field-type").value,
    required: row.querySelector(".field-required").checked,
    unique: row.querySelector(".field-unique").checked,
    position,
  })).filter((field) => field.name.trim() || field.label.trim());
  const entity = {
    name: document.querySelector("#entity-name").value,
    singularName: document.querySelector("#entity-name").value,
    description: document.querySelector("#entity-description").value,
  };
  const errorBox = document.querySelector("#entity-error");
  try {
    await window.go.main.App.CreateEntity(entity, fields);
    await listEntities();
  } catch (error) {
    errorBox.textContent = String(error);
    errorBox.classList.remove("hidden");
  }
}

async function openEntity(entityID) {
  selectedEntity = entities.find((entity) => entity.id === entityID) || null;
  renderEntityList();
  if (selectedEntity) await renderRecords();
}

async function renderRecords() {
  document.querySelector("#workspace").innerHTML = `
    <div class="card bg-base-100 shadow">
      <div class="card-body">
        <h2 class="card-title">${escapeHtml(selectedEntity.name)} records</h2>
        <button id="show-record-form" class="btn btn-primary btn-sm w-fit">New record</button>
        <div id="record-form"></div>
        <div class="overflow-x-auto"><table class="table" id="record-table"></table></div>
      </div>
    </div>
  `;
  document.querySelector("#show-record-form").addEventListener("click", showRecordForm);
  await refreshRecords();
}

function showRecordForm() {
  document.querySelector("#record-form").innerHTML = `
    <div class="grid gap-3 md:grid-cols-2">
      ${selectedEntity.fields.map((field) => `
        <label class="form-control">
          <span class="label-text mb-1">${escapeHtml(field.label)}${field.required ? " *" : ""}</span>
          ${field.fieldType === "boolean"
            ? `<input type="checkbox" class="record-value checkbox" data-field="${escapeHtml(field.name)}" />`
            : `<input type="${field.fieldType === "date" ? "date" : field.fieldType === "datetime" ? "datetime-local" : "text"}"
                class="record-value input input-bordered" data-field="${escapeHtml(field.name)}"
                ${field.required ? "required" : ""} />`}
        </label>
      `).join("")}
    </div>
    <button id="save-record" class="btn btn-primary btn-sm mt-3">Save record</button>
  `;
  document.querySelector("#save-record").addEventListener("click", saveRecord);
}

async function saveRecord() {
  const values = {};
  document.querySelectorAll("#record-form .record-value").forEach((input) => {
    values[input.dataset.field] = input.type === "checkbox" ? input.checked : input.value;
  });
  try {
    await window.go.main.App.CreateRecord(selectedEntity.id, values);
    document.querySelector("#record-form").innerHTML = "";
    await refreshRecords();
  } catch (error) {
    window.alert(String(error));
  }
}

async function refreshRecords() {
  const records = await window.go.main.App.ListRecords(selectedEntity.id);
  const fields = selectedEntity.fields;
  document.querySelector("#record-table").innerHTML = `
    <thead><tr>${fields.map((field) => `<th>${escapeHtml(field.label)}</th>`).join("")}</tr></thead>
    <tbody>${records.map((record) => `
      <tr>${fields.map((field) => `<td>${escapeHtml(formatValue(record[field.name]))}</td>`).join("")}</tr>
    `).join("")}</tbody>
  `;
}

function formatValue(value) {
  if (value === null || value === undefined) return "";
  if (typeof value === "boolean") return value ? "Yes" : "No";
  return String(value);
}

function escapeHtml(value) {
  const element = document.createElement("span");
  element.textContent = value == null ? "" : String(value);
  return element.innerHTML;
}

listEntities();
