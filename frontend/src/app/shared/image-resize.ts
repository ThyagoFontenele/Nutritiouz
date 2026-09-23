/**
 * Reduz a imagem para que o maior lado tenha no máximo `maxSide` px e a
 * reexporta em JPEG. Fotos de celular passam fácil de 3–8 MB; para a IA
 * estimar um prato, ~1024px bastam e o upload fica em algumas centenas de KB.
 *
 * Rejeita quando o navegador não consegue decodificar o arquivo (ex.: HEIC no
 * Chrome desktop).
 */
export async function resizeImage(file: Blob, maxSide = 1024, quality = 0.8): Promise<Blob> {
  // 'from-image' aplica a orientação do EXIF, senão fotos em retrato viram de lado.
  const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });

  try {
    const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height));
    const width = Math.round(bitmap.width * scale);
    const height = Math.round(bitmap.height * scale);

    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;

    const context = canvas.getContext('2d');
    if (!context) {
      throw new Error('Canvas 2D indisponível');
    }

    // JPEG não tem transparência: sem o fundo branco, um PNG transparente vira preto.
    context.fillStyle = '#fff';
    context.fillRect(0, 0, width, height);
    context.drawImage(bitmap, 0, 0, width, height);

    return await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob(
        blob => (blob ? resolve(blob) : reject(new Error('Falha ao gerar a imagem'))),
        'image/jpeg',
        quality,
      );
    });
  } finally {
    bitmap.close();
  }
}
