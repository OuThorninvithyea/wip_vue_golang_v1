import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useJoinLeft() {
    const joinLeftData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchJoinLeft = async () => {
        loading.value = true;
        try {
            const response = await api.get("/join/left");
            joinLeftData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchJoinLeft();
    });

    return { joinLeftData, loading, error };
}
