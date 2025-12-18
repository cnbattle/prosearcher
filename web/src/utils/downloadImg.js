export const downloadImage = (imgsrc, name) => { // Image URL and name to download
  var image = new Image()
  image.setAttribute('crossOrigin', 'anonymous')
  image.onload = function() {
    var canvas = document.createElement('canvas')
    canvas.width = image.width
    canvas.height = image.height
    var context = canvas.getContext('2d')
    context.drawImage(image, 0, 0, image.width, image.height)
    var url = canvas.toDataURL('image/png') // Get the base64 encoded data of the image

    var a = document.createElement('a') // Create an anchor element
    var event = new MouseEvent('click') // Create a click event
    a.download = name || 'photo' // Set the image name
    a.href = url // Set the generated URL as the href attribute of the anchor
    a.dispatchEvent(event) // Trigger the click event on the anchor
  }
  image.src = imgsrc
}
