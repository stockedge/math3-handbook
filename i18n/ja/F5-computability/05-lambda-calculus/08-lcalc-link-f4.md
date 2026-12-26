---
title: 「リンク: Lean で入力された用語」
---

## タイプ {#sec:lcalc-typed-link link=F4} を持つ λ 項

このセクションは、この章を F4 (@def:typ-typed-term) の [[typed-term|typed term]] にリンクします。 `fun x => x + 1`などのLeanの項は[[lambda-abstraction|lambda abstraction]]、$\lambda x.\, x + 1$であり、それを`3`に適用して計算するのがβステップである。Leanの定義的等価性 (@def:typ-definitional-equality) にはβ変換が含まれるため、`rfl` は $(\lambda x.\, M) N = M[N/x]$ を証明します。

違いは種類です。各Lean項には型があり、関数には [[関数型|関数型]] $\alpha \to \beta$ があり、どの引数を取るかを示します。 $\lambda x.\, x x$ という用語には型がありません。$x \colon \alpha$ の場合、$x x$ には $x \colon \alpha \to \beta$ も必要であり、$\alpha$ と $\alpha \to \beta$ は型がありません。 F7 が証明しているように、単純に入力された項は常に正規形に達するため、すべての部分再帰関数を定義することはできません。

教会数字はタイプを保持します。数値 $c_n$ は関数 $f \colon \alpha \to \alpha$ と開始 $x \colon \alpha$ を取るため、タイプ $(\alpha \to \alpha) \to \alpha \to \alpha$ を持ち、$\mathsf{succ}$ および $\mathsf{add}$ の @eq:lcalc-arith の項は次のように入力されます。

```lean
def Church (α : Type) := (α → α) → α → α

variable {α : Type}

def Church.add (m n : Church α) : Church α := fun f x => m f (n f x)

def two : Church α := fun f x => f (f x)
def three : Church α := fun f x => f (f (f x))
def five : Church α := fun f x => f (f (f (f (f x))))

example : Church.add (two : Church α) three = five := rfl
```

カーネルは両辺を $\lambda f x.\, f^5 x$ に縮小します。 Lean は、固定点からではなく、再帰子と十分に根拠のある再帰から再帰を取得し、`partial` とマークされたプログラムを証明から除外します。

$\mathsf{mult}$の数字と、$m + n$の数字が$m$と$n$の数字の和である証明は、@exr:lcalc-leanです。
