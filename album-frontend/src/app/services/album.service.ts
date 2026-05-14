import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

@Injectable({
  providedIn: 'root'
})
export class AlbumService {
  private http = inject(HttpClient);
  private readonly apiUrl = 'http://localhost:8080/api/Album';

  private convertToFormData(albumData: any, file: File | null, songs: any[], isEdit: boolean = false): FormData {
    const formData = new FormData();
    formData.append('Name', albumData.name);
    formData.append('Description', albumData.description || '');

    if (file) {
      formData.append('File', file);
    }

    songs.forEach((song: any, index: number) => {
      if (isEdit) {
        formData.append(`SongNames[]`, song.name);
      } else {
        formData.append(`SongName[]`, song.name);
      }
    });

    return formData;
  }

  getAlbums(searchText: string = ''): Observable<any[]> {
    return this.http.get<any[]>(`${this.apiUrl}?searchString=${searchText}`);
  }

  getAlbumById(id: number): Observable<any> {
    return this.http.get<any>(`${this.apiUrl}/${id}`);
  }

  createAlbum(albumData: any, file: File | null, songs: any[]): Observable<any> {
    const formData = this.convertToFormData(albumData, file, songs, false);
    return this.http.post(this.apiUrl, formData);
  }

  updateAlbum(id: number, albumData: any, file: File | null, songs: any[]): Observable<any> {
    const formData = this.convertToFormData(albumData, file, songs, true);
    return this.http.put(`${this.apiUrl}/${id}`, formData);
  }

  deleteAlbum(id: number): Observable<any> {
    return this.http.delete(`${this.apiUrl}/${id}`);
  }
}