import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClient } from '@angular/common/http';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './app.component.html',
  styleUrls: ['./app.component.css']
})
export class AppComponent {
  title = 'CSV Log Generator';
  selectedFile: File | null = null;
  uploadedFilename: string = '';
  isUploading = false;
  isGenerating = false;
  status: { type: 'success' | 'error' | '', message: string } = { type: '', message: '' };
  downloadUrl: string = '';
  selectedFormat: 'txt' | 'pdf' = 'txt';

  private apiUrl = 'http://localhost:8080/api';

  constructor(private http: HttpClient) {}

  onFileSelected(event: any) {
    const file = event.target.files[0];
    if (file && file.type === 'text/csv') {
      this.selectedFile = file;
      this.status = { type: '', message: '' };
    } else {
      this.status = { type: 'error', message: 'Please select a valid CSV file' };
      this.selectedFile = null;
    }
  }

  uploadFile() {
    if (!this.selectedFile) {
      this.status = { type: 'error', message: 'Please select a file first' };
      return;
    }

    this.isUploading = true;
    const formData = new FormData();
    formData.append('csvfile', this.selectedFile);

    this.http.post<any>(`${this.apiUrl}/upload`, formData).subscribe({
      next: (response) => {
        this.uploadedFilename = response.filename;
        this.status = { type: 'success', message: response.message };
        this.isUploading = false;
      },
      error: (error) => {
        this.status = { type: 'error', message: 'Upload failed: ' + error.error?.error || error.message };
        this.isUploading = false;
      }
    });
  }

  generateLogs() {
    if (!this.uploadedFilename) {
      this.status = { type: 'error', message: 'Please upload a file first' };
      return;
    }

    this.isGenerating = true;
    const payload = {
      filename: this.uploadedFilename,
      format: this.selectedFormat
    };

    this.http.post<any>(`${this.apiUrl}/generate-logs`, payload).subscribe({
      next: (response) => {
        this.downloadUrl = `${this.apiUrl}${response.download_url}`;
        this.status = { type: 'success', message: response.message };
        this.isGenerating = false;
      },
      error: (error) => {
        this.status = { type: 'error', message: 'Generation failed: ' + error.error?.error || error.message };
        this.isGenerating = false;
      }
    });
  }

  downloadFile() {
    if (this.downloadUrl) {
      window.open(this.downloadUrl, '_blank');
    }
  }
}