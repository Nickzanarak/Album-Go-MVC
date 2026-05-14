import { Component, OnInit , ChangeDetectorRef} from '@angular/core';
import { CommonModule } from '@angular/common';
import { AlbumService } from '../../services/album.service';
import { FormsModule } from '@angular/forms';
import { AlbumFormComponent } from '../album-form/album-form';

@Component({
  selector: 'app-album-list',
  standalone: true,
  imports: [CommonModule, FormsModule, AlbumFormComponent],
  templateUrl: './album-list.html'
})
export class AlbumListComponent implements OnInit {
  albums: any[] = [];
  searchText: string = '';
  isCreatePage: boolean = false;
  isEditPage: boolean = false;
  selectedAlbumId?: number;

  constructor(
    private albumService: AlbumService,
    private cdr: ChangeDetectorRef) {}

  ngOnInit(): void {
    this.fetchAlbums();
  }

  fetchAlbums() {
  this.albumService.getAlbums(this.searchText).subscribe({
    next: (data) => {
      this.albums = data;
      this.cdr.detectChanges();
      
    },
    error: (err) => {
      console.error('Error fetching albums:', err);
    }
  });
}

  editAlbum(id?: number) {
    this.selectedAlbumId = id;
    this.isEditPage = true;
  }

  deleteAlbum(id?: number) {
    this.albumService.deleteAlbum(id!).subscribe({
      next: () => this.fetchAlbums(),
      error: (err) => console.error('Delete Error:', err)
    });
}

  onSaveComplete() {
    this.isCreatePage = false;
    this.fetchAlbums();
  }

  onEditComplete() {
    this.isEditPage = false;
    this.fetchAlbums();
  }
}