import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function usePosttwo() {
    const posttwoData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchPosttwo = async () => {
        loading.value = true;
        try {
            const response = await api.get("/posttwo");
            posttwoData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchPosttwo();
    });

    return { posttwoData, loading, error };
}
