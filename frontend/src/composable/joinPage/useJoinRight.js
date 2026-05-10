import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useJoinRight() {
    const joinRightData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchJoinRight = async () => {
        loading.value = true;
        try {
            const response = await api.get("/join/right");
            joinRightData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchJoinRight();
    });

    return { joinRightData, loading, error };
}
