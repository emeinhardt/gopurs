package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_A gopurs_runtime.Value
var once_Main_A sync.Once

func Get_Main_A() gopurs_runtime.Value {
	once_Main_A.Do(func() {
		cache_Main_A = gopurs_runtime.Value{Type: 9, IntVal: 4219254943, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_A
}

var cache_Main_B gopurs_runtime.Value
var once_Main_B sync.Once

func Get_Main_B() gopurs_runtime.Value {
	once_Main_B.Do(func() {
		cache_Main_B = gopurs_runtime.Value{Type: 9, IntVal: 4250879068, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_B
}

var cache_Main_C gopurs_runtime.Value
var once_Main_C sync.Once

func Get_Main_C() gopurs_runtime.Value {
	once_Main_C.Do(func() {
		cache_Main_C = gopurs_runtime.Value{Type: 9, IntVal: 2167983901, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_C
}

//go:noinline
func Get_Main_Word() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer((&Constructor_Main_Word{1, value0.IntVal, value1.StrVal()}))}
		})
	})
}

var cache_Main_Queued gopurs_runtime.Value
var once_Main_Queued sync.Once

func Get_Main_Queued() gopurs_runtime.Value {
	once_Main_Queued.Do(func() {
		cache_Main_Queued = gopurs_runtime.Value{Type: 9, IntVal: 650597643, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Queued
}

var cache_Main_Running gopurs_runtime.Value
var once_Main_Running sync.Once

func Get_Main_Running() gopurs_runtime.Value {
	once_Main_Running.Do(func() {
		cache_Main_Running = gopurs_runtime.Value{Type: 9, IntVal: 1757268217, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Running
}

var cache_Main_Finished gopurs_runtime.Value
var once_Main_Finished sync.Once

func Get_Main_Finished() gopurs_runtime.Value {
	once_Main_Finished.Do(func() {
		cache_Main_Finished = gopurs_runtime.Value{Type: 9, IntVal: 100243212, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Finished
}

func Get_Main_Failed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 270449853, UnsafePtr: unsafe.Pointer((&Constructor_Main_Failed{1, value0.StrVal()}))}
	})
}

func Get_Main_word() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_word(s_0_box.StrVal())
	})
}

func Get_Main_chooseWithFallback() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(token_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_chooseWithFallback(token_0_box, s_1_box.StrVal())
	})
}

func Get_Main_statusText() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_case_arg_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_statusText(_dollar_case_arg_0_0_box))
	})
}

func Get_Main_expect() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expected_0_box gopurs_runtime.Value, found_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_expect(expected_0_box.StrVal(), found_1_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_errors() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expected_0_box gopurs_runtime.Value, found_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StringArray(Call_Main_errors(expected_0_box.StrVal(), found_1_box.StrVal()))
	})
}

func Get_Main_validateJob() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_validateJob(name_0_box.StrVal(), status_1_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_validateJobNamed() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_validateJobNamed(name_0_box.StrVal(), status_1_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_collectJobErrors() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StringArray(Call_Main_collectJobErrors(name_0_box.StrVal(), status_1_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_1 := Call_Main_chooseWithFallback(gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer((&Constructor_Main_Word{1, int64(1), "old"}))}, "new")
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool((__local_var_0_1.Type == 9 && __local_var_0_1.IntVal == 2768108848) && ((((*Constructor_Main_Word)(__local_var_0_1.UnsafePtr).V0) == (int64(0))) && (((*Constructor_Main_Word)(__local_var_0_1.UnsafePtr).V1) == ("new")))))
		_unused4_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused4_1_2
		_unused11_2_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))}), "eq"), func() gopurs_runtime.Value {
			_v := Call_Main_validateJob("report", gopurs_runtime.Value{Type: 9, IntVal: 100243212, UnsafePtr: unsafe.Pointer(nil)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Get_Data_Unit_unit()}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused11_2_3
		_unused18_3_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))}), "eq"), func() gopurs_runtime.Value {
			_v := Call_Main_validateJob("wrong-name", gopurs_runtime.Value{Type: 9, IntVal: 100243212, UnsafePtr: unsafe.Pointer(nil)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("Expected report, found wrong-name", 33)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused18_3_4
		_unused25_4_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))}), "eq"), func() gopurs_runtime.Value {
			_v := Call_Main_validateJob("report", gopurs_runtime.Value{Type: 9, IntVal: 1757268217, UnsafePtr: unsafe.Pointer(nil)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("Expected finished, found running", 32)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused25_4_5
		_unused32_5_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))}), "eq"), func() gopurs_runtime.Value {
			_v := Call_Main_validateJobNamed("report", gopurs_runtime.Value{Type: 9, IntVal: 100243212, UnsafePtr: unsafe.Pointer(nil)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: Get_Data_Unit_unit()}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused32_5_6
		_unused39_6_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))}), "eq"), func() gopurs_runtime.Value {
			_v := Call_Main_validateJobNamed("wrong-name", gopurs_runtime.Value{Type: 9, IntVal: 100243212, UnsafePtr: unsafe.Pointer(nil)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("Expected report, found wrong-name", 33)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused39_6_7
		_unused46_7_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))}), "eq"), func() gopurs_runtime.Value {
			_v := Call_Main_validateJobNamed("report", gopurs_runtime.Value{Type: 9, IntVal: 1757268217, UnsafePtr: unsafe.Pointer(nil)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("Expected finished, found running", 32)}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused46_7_8
		arrayEq_arg_10 := Call_Main_collectJobErrors("report", gopurs_runtime.Value{Type: 9, IntVal: 100243212, UnsafePtr: unsafe.Pointer(nil)})
		_ = arrayEq_arg_10
		arrayEq_arg_11 := []string{}
		_ = arrayEq_arg_11
		_unused52_8_9 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_10
			arrayEq_rightValue := arrayEq_arg_11
			arrayEq_left_12 := arrayEq_leftValue
			_ = arrayEq_left_12
			arrayEq_right_12 := arrayEq_rightValue
			_ = arrayEq_right_12
			return slices.Equal(arrayEq_left_12, arrayEq_right_12)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused52_8_9
		arrayEq_arg_13 := Call_Main_collectJobErrors("wrong-name", gopurs_runtime.Value{Type: 9, IntVal: 100243212, UnsafePtr: unsafe.Pointer(nil)})
		_ = arrayEq_arg_13
		arrayEq_arg_14 := []string{"Expected report, found wrong-name"}
		_ = arrayEq_arg_14
		_unused58_9_12 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_13
			arrayEq_rightValue := arrayEq_arg_14
			arrayEq_left_15 := arrayEq_leftValue
			_ = arrayEq_left_15
			arrayEq_right_15 := arrayEq_rightValue
			_ = arrayEq_right_15
			return slices.Equal(arrayEq_left_15, arrayEq_right_15)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused58_9_12
		arrayEq_arg_15 := Call_Main_collectJobErrors("wrong-name", gopurs_runtime.Value{Type: 9, IntVal: 1757268217, UnsafePtr: unsafe.Pointer(nil)})
		_ = arrayEq_arg_15
		arrayEq_arg_16 := []string{"Expected report, found wrong-name", "Expected finished, found running"}
		_ = arrayEq_arg_16
		return gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_15
			arrayEq_rightValue := arrayEq_arg_16
			arrayEq_left_17 := arrayEq_leftValue
			_ = arrayEq_left_17
			arrayEq_right_17 := arrayEq_rightValue
			_ = arrayEq_right_17
			return slices.Equal(arrayEq_left_17, arrayEq_right_17)
			return true
		}()), gopurs_runtime.Value{})
	})
}

type Constructor_Main_A struct {
	Rc uint32
}

type Constructor_Main_B struct {
	Rc uint32
}

type Constructor_Main_C struct {
	Rc uint32
}

type Constructor_Main_Word struct {
	Rc uint32
	V0 int64
	V1 string
}

type Constructor_Main_Queued struct {
	Rc uint32
}

type Constructor_Main_Running struct {
	Rc uint32
}

type Constructor_Main_Finished struct {
	Rc uint32
}

type Constructor_Main_Failed struct {
	Rc uint32
	V0 string
}

func Call_Main_word(s_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer((&Constructor_Main_Word{1, int64(0), s_0}))}
}

func Call_Main_chooseWithFallback(token_0 gopurs_runtime.Value, s_1 string) gopurs_runtime.Value {
	fallback_2_0 := Call_Main_word(s_1)
	_ = fallback_2_0
	if token_0.Type == 9 {
		switch token_0.IntVal {
		case 4219254943:
			return gopurs_runtime.Value{Type: 9, IntVal: 4219254943, UnsafePtr: unsafe.Pointer(nil)}
		case 4250879068:
			return gopurs_runtime.Value{Type: 9, IntVal: 4250879068, UnsafePtr: unsafe.Pointer(nil)}
		case 2167983901:
			return gopurs_runtime.Value{Type: 9, IntVal: 2167983901, UnsafePtr: unsafe.Pointer(nil)}
		}
	}
	{
		return fallback_2_0
	}
}

func Call_Main_statusText(_dollar_case_arg_0_0 gopurs_runtime.Value) string {
	if _dollar_case_arg_0_0.Type == 9 {
		switch _dollar_case_arg_0_0.IntVal {
		case 650597643:
			return "queued"
		case 1757268217:
			return "running"
		case 100243212:
			return "finished"
		case 270449853:
			return (*Constructor_Main_Failed)(_dollar_case_arg_0_0.UnsafePtr).V0
		}
	}
	{
		return gopurs_runtime.Fail[string]("Failed pattern match")
	}
}

func Call_Main_expect(expected_0 string, found_1 string) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	{
		if (expected_0) == (found_1) {
			return struct {
				V0 string
				V1 gopurs_runtime.Value
				V2 bool
			}{"", Get_Data_Unit_unit(), true}
		}
	}
	{
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{gopurs_runtime.ConcatString4("Expected ", expected_0, ", found ", found_1), gopurs_runtime.Value{}, false}
	}
}

func Call_Main_errors(expected_0 string, found_1 string) []string {
	{
		if (expected_0) == (found_1) {
			return []string{}
		}
	}
	{
		return []string{gopurs_runtime.ConcatString4("Expected ", expected_0, ", found ", found_1)}
	}
}

func Call_Main_validateJob(name_0 string, status_1 gopurs_runtime.Value) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	__local_var_2_0 := Call_Main_expect("report", name_0)
	_ = __local_var_2_0
	var __t2 string
	if status_1.Type == 9 {
		switch status_1.IntVal {
		case 650597643:
			__t2 = "queued"
			goto end_branch_2
		case 1757268217:
			__t2 = "running"
			goto end_branch_2
		case 100243212:
			__t2 = "finished"
			goto end_branch_2
		case 270449853:
			__t2 = (*Constructor_Main_Failed)(status_1.UnsafePtr).V0
			goto end_branch_2
		}
	}
	{
		__t2 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_2:
	__local_var_3_1 := Call_Main_expect("finished", __t2)
	__pfn_3_0 := gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_4
	})
	if !(__local_var_2_0.V2) {
		return __local_var_2_0
	} else {
		__local_var_5_4 := Call_Data_Function_go__const(__pfn_3_0, __local_var_2_0.V1)
		if !(__local_var_3_1.V2) {
			return __local_var_3_1
		} else {
			return struct {
				V0 string
				V1 gopurs_runtime.Value
				V2 bool
			}{"", gopurs_runtime.Apply(__local_var_5_4, __local_var_3_1.V1), true}
		}
	}
}

func Call_Main_validateJobNamed(name_0 string, status_1 gopurs_runtime.Value) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	__local_var_2_0 := Call_Main_expect("report", name_0)
	_ = __local_var_2_0
	var __t2 string
	if status_1.Type == 9 {
		switch status_1.IntVal {
		case 650597643:
			__t2 = "queued"
			goto end_branch_2
		case 1757268217:
			__t2 = "running"
			goto end_branch_2
		case 100243212:
			__t2 = "finished"
			goto end_branch_2
		case 270449853:
			__t2 = (*Constructor_Main_Failed)(status_1.UnsafePtr).V0
			goto end_branch_2
		}
	}
	{
		__t2 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_2:
	__local_var_3_1 := Call_Main_expect("finished", __t2)
	__pfn_3_0 := gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_4
	})
	if !(__local_var_2_0.V2) {
		return __local_var_2_0
	} else {
		__local_var_5_4 := Call_Data_Function_go__const(__pfn_3_0, __local_var_2_0.V1)
		if !(__local_var_3_1.V2) {
			return __local_var_3_1
		} else {
			return struct {
				V0 string
				V1 gopurs_runtime.Value
				V2 bool
			}{"", gopurs_runtime.Apply(__local_var_5_4, __local_var_3_1.V1), true}
		}
	}
}

func Call_Main_collectJobErrors(name_0 string, status_1 gopurs_runtime.Value) []string {
	concatArr_arg_0 := Call_Main_errors("report", name_0)
	_ = concatArr_arg_0
	var __t1 string
	if status_1.Type == 9 {
		switch status_1.IntVal {
		case 650597643:
			__t1 = "queued"
			goto end_branch_1
		case 1757268217:
			__t1 = "running"
			goto end_branch_1
		case 100243212:
			__t1 = "finished"
			goto end_branch_1
		case 270449853:
			__t1 = (*Constructor_Main_Failed)(status_1.UnsafePtr).V0
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_1:
	concatArr_arg_2 := Call_Main_errors("finished", __t1)
	return func() []string {
		concatNat_l_3 := concatArr_arg_0
		concatNat_r_3 := concatArr_arg_2
		if len(concatNat_l_3) == 0 {
			return concatNat_r_3
		}
		if len(concatNat_r_3) == 0 {
			return concatNat_l_3
		}
		concatNat_out_3 := make([]string, len(concatNat_l_3)+len(concatNat_r_3))
		copy(concatNat_out_3, concatNat_l_3)
		copy(concatNat_out_3[len(concatNat_l_3):], concatNat_r_3)
		return concatNat_out_3
	}()
}
