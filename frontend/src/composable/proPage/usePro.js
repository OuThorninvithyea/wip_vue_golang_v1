import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useProPost() {
    const proData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchProPost = async () => {
        loading.value = true;
        try {
            const response = await api.get("/pro");
            proData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchProPost();
    });

    return { proData, loading, error };
}
