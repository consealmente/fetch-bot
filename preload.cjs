const {contextBridge,ipcRenderer}=require('electron');
contextBridge.exposeInMainWorld('vital',{
 request:(route,data)=>ipcRenderer.invoke('vital:request',route,data),
 copy:text=>ipcRenderer.invoke('vital:copy',text),
 updateCheck:()=>ipcRenderer.invoke('vital:update-check'),
 updateInstall:()=>ipcRenderer.invoke('vital:update-install'),
 save:(text,name)=>ipcRenderer.invoke('vital:save',text,name)
});
