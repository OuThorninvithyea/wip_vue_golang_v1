import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useProject() {
    const projectData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchProject = async () => {
        loading.value = true;
        try {
            const response = await api.get("/project");
            projectData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchProject();
    });

    return { projectData, loading, error };
}
