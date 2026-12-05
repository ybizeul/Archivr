# Text recognition (OCR)

Archivr reads every document so you can search its text. It uses [Tesseract](https://github.com/tesseract-ocr/tesseract) for images and scans, and [Poppler](https://poppler.freedesktop.org) to read and render PDFs.

The Docker image includes both, with English and French.

## How a document is read

1. A PDF with a **text layer** is read directly with `pdftotext`. Less than 20 characters counts as no text layer.
2. Otherwise, the first 40 pages are rendered and read page by page, with the configured languages.
3. Images (PNG, JPEG, TIFF, WebP) are read with Tesseract directly.

The render resolution follows the scan, between 150 and 300 dpi. A 150 ppi scan is rendered at 150 dpi, which is about twice as fast as 300 dpi with the same numbers read.

### Turning pages upright

Each page is turned before it is read. If the document has a saved rotation (from the rotate buttons), that turn is used. Otherwise Tesseract's orientation detection decides, and it is applied only when Tesseract is confident. The file on disk is never changed.

Changing a document's rotation reads its text again.

## Settings

Set these in **Admin → Text recognition**:

| Setting | Notes |
| --- | --- |
| Enabled | Turns recognition on or off. |
| Languages | Tesseract codes joined by `+`, such as `eng+fra`. |
| Time limit per page | 30 to 1800 seconds. Rendering a page and reading it both count against that page's limit. |

The same screen reports which engines were found, which languages are installed, and how many documents have no text.

## Statuses

| Status | Meaning |
| --- | --- |
| `pending` | Queued, or being read. |
| `done` | Text was stored. |
| `failed` | An error occurred. A page that runs past its time limit fails the document, with the page number in the error. |
| `skipped` | No OCR engine is installed. |

## Fixing documents

- **Run OCR again** on a document reads its text again.
- **Admin → Text recognition → Run OCR again** queues every document that has no text: those that failed, were skipped, or stored nothing. Use it after you install Tesseract, add a language, or raise the time limit.

## Good to know

- Work is queued on import and re-queued by a scanner every 30 seconds, so a restart never loses pending documents.
- A shutdown cancels running jobs. They stay `pending` and start again on the next run.
- Documents read with an older version keep their old text until you run OCR again.
- Without Tesseract installed, documents are marked `skipped`. Without Poppler, PDFs get no text and no preview.

## Adding a language

The container ships with `eng` and `fra`. To read other languages, build an image that installs the matching Alpine `tesseract-ocr-data-<lang>` package, then add the code to **Languages**.

```dockerfile
FROM ghcr.io/ybizeul/archivr:latest
USER root
RUN apk add --no-cache tesseract-ocr-data-deu
USER archivr
```

Then set the languages to `eng+fra+deu`.
