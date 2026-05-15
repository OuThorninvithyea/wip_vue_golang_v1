import { onMounted, ref} from "vue";
import api from "@/api/axios";

export function useProjectRightSidebar(){
    const projectRightSidebarData = ref(null);
    const loading = ref(false)
    const error = ref(null)

    const fetchProjectSidebar = async() => {
        loading.value = true;
        try {
            const response = await api.get("/getProjectRightSidebar")
            projectRightSidebarData.value = response.data
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchProjectSidebar();
    })
    return {projectRightSidebarData, loading, error}
}