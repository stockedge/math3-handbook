---
title: 「リーンの候補者」
---

候補の定義は用語全体にわたって定量化され、$\forall X.A$ の解釈はすべての候補にわたって定量化されます。Leanでは、用語のセットは述語 `R : T → Prop` であり、すべての候補に対する量化子は `∀ R : T → Prop, ...` 形式の用語です。このセクションでは、Leanで条件を記述し、`Prop` (@sec:sysf-impredicative) の予測不可能性が証明される場所を示します。

以下のコードは、1 ステップ削減 `Step` と述語 `Neutral` を備えたあらゆるタイプの項 `T` に対して機能します。 SN は帰納的述語です。項は、そのすべての 1 ステップ還元が SN にある場合に SN にあります。これは、@prop:girsn-sn-candidate の CR3 の証明の形式です。候補は、条件ごとに 1 つのフィールドを持つ構造体です。

```lean
namespace Girsn
universe u
variable {T : Type u} (Step : T → T → Prop) (Neutral : T → Prop)

inductive SN : T → Prop where
  | intro {m : T} : (∀ n, Step m n → SN n) → SN m

structure Candidate (R : T → Prop) : Prop where
  cr1 : ∀ m, R m → SN Step m
  cr2 : ∀ m n, R m → Step m n → R n
  cr3 : ∀ m, Neutral m → (∀ n, Step m n → R n) → R m

theorem sn_candidate : Candidate Step Neutral (SN Step) where
  cr1 := fun _ h => h
  cr2 := fun _ _ h hs => match h with | .intro k => k _ hs
  cr3 := fun _ _ k => .intro k
```

@prop:girsn-forall の共通部分は、@def:girsn-interpretation の $\forall X.A$ の句であり、`F R` は、$X$ が `R` として読み取られるときの $A$ の解釈です。

```lean
def Inter (F : (T → Prop) → T → Prop) : T → Prop :=
  fun m => ∀ R, Candidate Step Neutral R → F R m

theorem inter_candidate (F : (T → Prop) → T → Prop)
    (hF : ∀ R, Candidate Step Neutral R → Candidate Step Neutral (F R)) :
    Candidate Step Neutral (Inter Step Neutral F) where
  cr1 := fun m h => (hF _ (sn_candidate Step Neutral)).cr1 m (h _ (sn_candidate Step Neutral))
  cr2 := fun m n h hs R hR => (hF R hR).cr2 m n (h R hR) hs
  cr3 := fun m hn k R hR => (hF R hR).cr3 m hn (fun n hs => k n hs R hR)
end Girsn
```

`cr1` の証明では、@thm:girsn-candidates の証明と同様に、候補 SN が使用されます。つまり、ファミリーにはメンバーが必要です。 Lean 4.36.0 ではファイルがチェックされ、公理に依存していないことが `#print axioms Girsn.inter_candidate` によって報告されます。

`Inter` のタイプは、予測不能性を示しています。 `#check @Girsn.Inter` が与える

```text
{T : Type u_1} → (T → T → Prop) → (T → Prop) → ((T → Prop) → T → Prop) → T → Prop
```

値 `Inter Step Neutral F m` は、`Type u` のタイプであるすべての `R : T → Prop` を定量化しますが、依然として `Prop` です。したがって、`Inter Step Neutral F` は再び述語 `T → Prop` であり、それを定量化する `R` の 1 つであり、後の証明でそれを `hF` にフィードできます。これは、@thm:girsn-adequacy のケース ${\forall}\mathrm{E}$ のステップであり、候補 $[\![C]\!]\rho$ が同じ交差点によって構築される可能性があります。 `Type` のような用語のセットでは、同じ定義が宇宙から消えます。

```lean
def InterT (F : (Nat → Type) → Nat → Type) (m : Nat) := ∀ R : Nat → Type, F R m
#check @InterT   -- ((Nat → Type) → Nat → Type) → Nat → Type 1
```

結果は `Type 1` にあるため、`InterT F` は `R : Nat → Type` の 1 つではないため、`F` に戻すことはできません。宇宙の階層があり、予測的な並べ替えがない述語理論では、この形式で $\forall X.A$ の解釈を述べることができません。 Lean での @thm:girsn-girard の完全な証明には、de Bruijn インデックス、置換補題、および @thm:girsn-adequacy の帰納法を備えたシステム F の項が追加され、@exr:girsn-lean-cr2 がそれを開始します。
