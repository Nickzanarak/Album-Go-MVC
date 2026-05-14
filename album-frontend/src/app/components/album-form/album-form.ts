import { Component, inject, Input, OnInit, Output, EventEmitter, ChangeDetectorRef } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, FormArray, Validators } from '@angular/forms';
import { AlbumService } from '../../services/album.service';

@Component({
  selector: 'app-album-form',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './album-form.html'
})
export class AlbumFormComponent implements OnInit {

  @Input() albumId?: number;
  @Output() saveComplete = new EventEmitter<void>();
  @Output() cancel = new EventEmitter<void>();

  albumForm: FormGroup;
  previewImage: string | null = null;
  selectedFile: File | null = null;
  showFileError: boolean = false;

  private albumService = inject(AlbumService);
  private fb = inject(FormBuilder);
  private cdr = inject(ChangeDetectorRef);

  get isEdit(): boolean {
    return !!this.albumId;
  }

  constructor() {
    this.albumForm = this.fb.group({
      name: ['', Validators.required],
      description: [''],
      songs: this.fb.array([])
    });
  }

  ngOnInit() {
    if (this.isEdit) {
      this.loadAlbumData();
    }
  }

  loadAlbumData() {
    this.albumService.getAlbumById(this.albumId!).subscribe({
      next: (data) => {
        this.albumForm.patchValue({
          name: data.name,
          description: data.description
        });

        if (data.file?.filePath) {
          this.previewImage = 'http://localhost:8080' + data.file.filePath;
        }

        const songArray = this.albumForm.get('songs') as FormArray;
        songArray.clear();
        data.songs.forEach((song: any) => {
          songArray.push(this.fb.group({
            id: [song.id],
            name: [song.name, Validators.required]
          }));
        });
      },
      error: () => alert('ไม่สามารถโหลดข้อมูลได้')
    });
  }

  get songForms() {
    return this.albumForm.get('songs') as FormArray;
  }

  addSong() {
    this.songForms.push(this.fb.group({
      id: [0],
      name: ['', Validators.required]
    }));
  }

  removeSong(index: number) {
    this.songForms.removeAt(index);
  }

  onFileSelected(event: any) {
  const file = event.target.files[0];
  if (file) {
    this.selectedFile = file;
    this.showFileError = false;
    const reader = new FileReader();
    reader.onload = () => {
      this.previewImage = null;

      setTimeout(() => {
        this.previewImage = reader.result as string;
        this.cdr.detectChanges();        
      }, 0);

    };
    reader.readAsDataURL(file);
  }
}

  onFileCancel(event: Event) {
    event.preventDefault();
    event.stopPropagation();
  }

  saveAlbum() {
    if (!this.isEdit && !this.selectedFile) {
      this.showFileError = true;
      return;
    }

    if (this.albumForm.invalid) return;

    const action = this.isEdit
      ? this.albumService.updateAlbum(
          this.albumId!,
          this.albumForm.value,
          this.selectedFile,
          this.albumForm.value.songs
        )
      : this.albumService.createAlbum(
          this.albumForm.value,
          this.selectedFile,
          this.albumForm.value.songs
        );

    action.subscribe({
      next: () => this.saveComplete.emit(),
      error: (err) => {
        console.error('Error:', err);
        alert('เกิดข้อผิดพลาดในการบันทึกข้อมูล');
      }
    });
  }

  onBack(event?: Event) {
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
    this.cancel.emit();
  }
}