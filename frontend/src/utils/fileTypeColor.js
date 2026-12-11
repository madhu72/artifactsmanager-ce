// Get color class for file type
export const getFileTypeColor = (mimeType, fileName) => {
  const extension = fileName ? fileName.split('.').pop().toLowerCase() : '';

  if (mimeType?.includes('pdf') || extension === 'pdf') {
    return 'text-red-500';
  }
  if (mimeType?.startsWith('image/') || ['jpg', 'jpeg', 'png', 'gif', 'svg', 'webp'].includes(extension)) {
    return 'text-purple-500';
  }
  if (mimeType?.startsWith('video/') || ['mp4', 'avi', 'mov', 'wmv'].includes(extension)) {
    return 'text-pink-500';
  }
  if (mimeType?.startsWith('audio/') || ['mp3', 'wav', 'ogg'].includes(extension)) {
    return 'text-green-500';
  }
  if (['zip', 'rar', '7z', 'tar', 'gz'].includes(extension)) {
    return 'text-yellow-500';
  }
  const codeExtensions = ['js', 'jsx', 'ts', 'tsx', 'py', 'java', 'cpp', 'go'];
  if (codeExtensions.includes(extension)) {
    return 'text-blue-500';
  }
  if (['xls', 'xlsx', 'csv'].includes(extension)) {
    return 'text-emerald-500';
  }
  if (['doc', 'docx', 'txt', 'md'].includes(extension)) {
    return 'text-indigo-500';
  }

  return 'text-gray-500';
};
