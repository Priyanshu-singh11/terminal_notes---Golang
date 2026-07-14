<div align="center">

<img src="https://img.icons8.com/fluency/96/villa.png" width="80" alt="Wanderlust logo" />

# Wanderlust

**An Airbnb-inspired full-stack web app for listing, discovering, and booking unique places to stay.**

Built with a clean MVC architecture and production-grade tooling.

<br/>

[![Live Demo](https://img.shields.io/badge/Live_Demo-wanderlust-FF385C?style=for-the-badge&logo=vercel&logoColor=white)](https://wanderlust-acx2.onrender.com/listings)
[![Node.js](https://img.shields.io/badge/node.js-6DA55F?style=for-the-badge&logo=node.js&logoColor=white)](https://nodejs.org/)
[![Express.js](https://img.shields.io/badge/express.js-404d59?style=for-the-badge&logo=express&logoColor=61DAFB)](https://expressjs.com/)
[![MongoDB](https://img.shields.io/badge/MongoDB-4ea94b?style=for-the-badge&logo=mongodb&logoColor=white)](https://www.mongodb.com/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=for-the-badge)](LICENSE)

[View Demo](https://wanderlust-acx2.onrender.com/listings) &nbsp;·&nbsp; [Report Bug](../../issues) &nbsp;·&nbsp; [Request Feature](../../issues)

</div>

<br/>

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/compass.png" width="40" />
</td>
<td>

## Overview

Wanderlust is a full-stack property listing and booking platform inspired by Airbnb. Users can browse listings, view detailed information with location maps, create and manage their own listings, leave reviews, and securely sign in — all wrapped in a clean, responsive UI following the **MVC (Model–View–Controller)** pattern for maintainable, scalable code.

</td>
</tr>
</table>

---

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/hand-with-pen.png" width="40" />
</td>
<td>

## Features

</td>
</tr>
</table>

| Icon | Feature | Description |
|:---:|---|---|
| <img src="https://img.icons8.com/fluency/32/list.png" width="24"/> | **Browse Listings** | Explore all available stays with images, pricing, and location details |
| <img src="https://img.icons8.com/fluency/32/search.png" width="24"/> | **Search & Filter** | Find listings by category, location, or keyword |
| <img src="https://img.icons8.com/fluency/32/add-property.png" width="24"/> | **Create & Edit Listings** | Authenticated users can list new properties and update existing ones |
| <img src="https://img.icons8.com/fluency/32/delete-forever.png" width="24"/> | **Confirmed Deletion** | Delete actions trigger a lightweight confirmation popup (SweetAlert2) before anything is removed — no accidental deletes |
| <img src="https://img.icons8.com/fluency/32/edit-property.png" width="24"/> | **Reviews & Ratings** | Leave star ratings and comments on any listing |
| <img src="https://img.icons8.com/fluency/32/map.png" width="24"/> | **Interactive Maps** | Each listing displays its location on an embedded map |
| <img src="https://img.icons8.com/fluency/32/lock.png" width="24"/> | **Authentication** | Secure sign-up / login with session-based auth and access control |
| <img src="https://img.icons8.com/fluency/32/image.png" width="24"/> | **Image Uploads** | Cloud-based image storage for listing photos |
| <img src="https://img.icons8.com/fluency/32/error.png" width="24"/> | **Error Handling** | Centralized error handling with user-friendly flash messages |
| <img src="https://img.icons8.com/fluency/32/responsive.png" width="24"/> | **Responsive UI** | Mobile-first design that adapts across all screen sizes |

---

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/settings.png" width="40" />
</td>
<td>

## Tech Stack

</td>
</tr>
</table>

<div align="center">

| Layer | Technology |
|---|---|
| **Runtime** | Node.js |
| **Framework** | Express.js |
| **Database** | MongoDB + Mongoose |
| **Templating** | EJS + EJS-Mate |
| **Styling** | Bootstrap / CSS3 |
| **Auth** | Passport.js |
| **File Storage** | Cloudinary |
| **Maps** | Mapbox / Leaflet |
| **UX Popups** | SweetAlert2 |
| **Deployment** | Render |

</div>

---

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/organization-chart-people.png" width="40" />
</td>
<td>

## Architecture (MVC)

</td>
</tr>
</table>

```
wanderlust/
├── controllers/        # Business logic for each resource
├── models/              # Mongoose schemas (Listing, Review, User)
├── routes/               # Express route definitions
├── views/                # EJS templates
├── public/               # Static assets (CSS, JS, images)
├── utils/                # Helper functions, custom error classes
├── middleware.js         # Auth & validation middleware
├── schema.js             # Joi validation schemas
├── app.js                # Application entry point
└── cloudConfig.js         # Cloudinary configuration
```

---

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/hard-drive.png" width="40" />
</td>
<td>

## Getting Started

</td>
</tr>
</table>

### Prerequisites

- Node.js (v16 or higher)
- MongoDB (local instance or Atlas cluster)
- Cloudinary account (for image uploads)
- Mapbox access token (for maps)

### Installation

```bash
# Clone the repository
git clone https://github.com/<your-username>/wanderlust.git
cd wanderlust

# Install dependencies
npm install

# Set up environment variables
cp .env.example .env
```

### Environment Variables

Create a `.env` file in the root directory with the following:

```env
ATLASDB_URL=your_mongodb_connection_string
SECRET=your_session_secret
CLOUD_NAME=your_cloudinary_cloud_name
CLOUD_API_KEY=your_cloudinary_api_key
CLOUD_API_SECRET=your_cloudinary_api_secret
MAP_TOKEN=your_mapbox_access_token
```

### Run Locally

```bash
node app.js
# or with live reload
nodemon app.js
```

The app will be running at `http://localhost:8080`.

---

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/trash.png" width="40" />
</td>
<td>

## Delete Confirmation UX

</td>
</tr>
</table>

Instead of deleting a listing or review the instant a button is clicked, Wanderlust uses **SweetAlert2** popups to confirm destructive actions first:

```js
document.querySelectorAll(".delete-form").forEach((form) => {
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    Swal.fire({
      title: "Are you sure?",
      text: "This action cannot be undone.",
      icon: "warning",
      showCancelButton: true,
      confirmButtonColor: "#FF385C",
      cancelButtonColor: "#6c757d",
      confirmButtonText: "Yes, delete it",
    }).then((result) => {
      if (result.isConfirmed) form.submit();
    });
  });
});
```

This prevents accidental data loss and gives users a clear, styled confirmation step before any listing or review is permanently removed.

---

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/collaboration.png" width="40" />
</td>
<td>

## Contributing

</td>
</tr>
</table>

Contributions are welcome. To contribute:

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m "Add amazing feature"`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

<table>
<tr>
<td width="70">
<img src="https://img.icons8.com/fluency/48/certificate.png" width="40" />
</td>
<td>

## License

</td>
</tr>
</table>

Distributed under the **MIT License**. See [`LICENSE`](LICENSE) for details.

---

<div align="center">

<img src="https://img.icons8.com/fluency/32/like.png" width="24"/>

**If you find this project useful, consider giving it a star.**

[Live Demo](https://wanderlust-acx2.onrender.com/listings) &nbsp;·&nbsp; [Report Bug](../../issues) &nbsp;·&nbsp; [Request Feature](../../issues)

</div>
