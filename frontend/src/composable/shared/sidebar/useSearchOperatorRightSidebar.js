import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useSearchOperatorRightSidebar(){
    const operatorsData = ref({});
    const loading = ref(false);
    const error = ref(null);

    const fetchSearchOperator = async() => {
        loading.value = true;
        try {
            const response = await api.get('/getSearchOperatorRightSidebar');
            operatorsData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchSearchOperator();
    });
    return {operatorsData, loading, error};
}
