function removeSubfolders(folder: string[]): string[] {
    folder.sort((a, b) => a.length - b.length);

    let i = 0;
    while (i < folder.length) {
        const path = folder[i];

         const reg = new RegExp("^" + path + "/");

        for (let j = folder.length - 1; j > i; j--) {
            if (folder[j].match(reg)) {
                folder.splice(j, 1);
            }
        }

        i++;
    }

    return folder;
}
