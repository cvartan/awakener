# awakener
Сервис пробуждения виртуальной машины по сети (wake-on-lan)


Добавление прав на доступ к порту 9 для обычных пользователей:
```bash
sudo sysctl -w net.ipv4.ip_unprivileged_port_start=9
```

Добавление команды запуска в параметры подключения в Remmina (before connection):
```bash
bash -c 'wakeonlan {MAC_ADDRESS} && while ! timeout 1 bash -c "</dev/tcp/{VM_IP}/3389" 2>/dev/null; do sleep 1; done'
```
, где:
- {MAC_ADDRESS} - mac-адрес виртуальной машины
- {VM_IP} - ip-адрес виртуальной машины (или полное сетевое имя)

Формат файла с перечнем виртуальных машин
```json
[
    {
        "mac": "MAC_ADDRESS",
        "vmid": "Virtual machine ID"
    }
]
```